# Document Summarizer API — Go backend

A Go port of the Python/FastAPI backend in [`backend/`](../backend), providing the
same HTTP contract so the existing Angular frontend can point at either
implementation without changes. It uploads a `.pdf` or `.txt` file, extracts
its text, and asks an AWS Bedrock model (behind a Bedrock Guardrail) to
summarize it or answer questions about it, streaming the response back over
Server-Sent Events (SSE).

## Requirements

- Go 1.22+ (uses the stdlib `net/http` method+path routing added in 1.22)
- AWS credentials with `bedrock:InvokeModel` and
  `bedrock:InvokeModelWithResponseStream` on the target model's resource ARN,
  resolvable via the standard AWS SDK credential chain (environment
  variables, shared `~/.aws/credentials` profile, or an IAM role)

## Running

```bash
cd backendGo
cp .env.example .env   # optional — defaults work out of the box except AWS creds
go run ./cmd/server
```

The server listens on `http://localhost:8000` by default (`PORT`/`HOST` in
`.env`). Build a binary with:

```bash
go build -o bin/server ./cmd/server
./bin/server
```

## Configuration

All settings have defaults and can be overridden via environment variables
or a `.env` file in the working directory (environment variables win if both
are set), mirroring `pydantic-settings` in the Python backend:

| Variable | Default | Purpose |
|---|---|---|
| `BEDROCK_MODEL_ID` | `amazon.nova-micro-v1:0` | Bedrock model invoked for summarize/chat |
| `BEDROCK_REGION` | `ap-southeast-2` | AWS region for the Bedrock endpoint |
| `GUARDRAIL_ID` | `1r4z684j8o4f` | Bedrock Guardrail applied to every call |
| `GUARDRAIL_VERSION` | `1` | Guardrail version |
| `ALLOWED_ORIGINS` | `http://localhost:4200` | Comma-separated CORS allow-list |
| `HOST` | `0.0.0.0` | Bind address |
| `PORT` | `8000` | Bind port |

See `.env.example` for a ready-to-copy template.

## Architecture

```
backendGo/
├── cmd/server/main.go        entrypoint: config, wiring, graceful shutdown
├── internal/
│   ├── config/                env + .env loading → Settings
│   ├── schema/                JSON request/response contracts
│   ├── apierror/              typed error carrying an HTTP status code
│   ├── service/
│   │   ├── validation.go      upload validation (extension, size, MIME, style, page count, text length)
│   │   ├── extract.go         dispatches text extraction by file type
│   │   ├── pdf.go             PDF page count + text extraction
│   │   └── bedrock.go         AWS Bedrock client: blocking + streaming invocation
│   ├── api/
│   │   ├── handler.go         shared upload parsing + validate/extract pipeline
│   │   ├── health.go          GET /health
│   │   ├── summarize.go       POST /summarize, POST /summarize-stream
│   │   ├── chat.go            POST /chat-stream
│   │   ├── sse.go             Server-Sent Events writer
│   │   └── errors.go          error → JSON response translation
│   └── app/app.go             router, CORS middleware, request logging
```

This mirrors the Python backend's `app/{config,schemas,services,api}` layout
one-to-one, so the two implementations are easy to compare and keep in sync.

### Design notes

- **No web framework.** Go 1.22's `http.ServeMux` supports `"POST /path"`
  patterns natively, so routing needs no third-party router. Handlers depend
  only on the standard library plus the AWS SDK and a PDF parser.
- **Errors carry their HTTP status.** `apierror.Error` plays the role of
  FastAPI's `HTTPException`: validation and service code returns one, and
  only the `api` package's `writeError` translates it into a response body,
  keeping status codes out of business logic.
- **Streaming is a channel, not a callback.** `BedrockClient.StreamSummary`
  and `StreamChat` return a `<-chan service.SSEEvent`; the `api` package
  drains it into `data: ...\n\n` lines and flushes after each one. This
  keeps the service package transport-agnostic — it has no knowledge of
  `http.ResponseWriter`.
- **Upload size is capped twice.** `http.MaxBytesReader` bounds the request
  body during multipart parsing (protecting server memory), and
  `Validator.ValidateFileSize` re-checks the exact 5 MB limit and reports it
  with the same `413` + human-readable message as the Python backend. If the
  transport-level cap trips first, it's translated back into that same
  response rather than leaking a raw parser error.
- **Graceful shutdown.** `main.go` listens for `SIGINT`/`SIGTERM` and gives
  in-flight requests (including long-lived SSE streams) up to 10 seconds to
  finish via `http.Server.Shutdown`.

## API

Identical wire format to the Python backend — see the root
[`CLAUDE.md`](../CLAUDE.md#sse-wire-format) for the SSE format shared by both.

### `GET /health`
Returns `{"status": "ok"}`.

### `POST /summarize`
Multipart form: `file` (`.pdf` or `.txt`), `style` (`brief` | `bullets` |
`detailed`, default `brief`). Returns
`{"filename": "...", "style": "...", "summary": "..."}`.

### `POST /summarize-stream`
Same inputs as `/summarize`. Response is `text/event-stream`:
`data: {"text": "..."}\n\n` per chunk, `data: [DONE]\n\n` on completion,
`data: {"error": "..."}\n\n` on failure.

### `POST /chat-stream`
Multipart form: `file`, `question`, `history` (JSON array of
`{"role": "user"|"assistant", "content": "..."}`, default `[]`). Streams an
answer grounded in the document using the same SSE format as above.

## Validation rules

Identical limits to the Python backend's `ValidationService`:

- Extensions: `.pdf`, `.txt` only
- Max upload size: 5 MB (`413` if exceeded)
- PDFs must start with the `%PDF` magic bytes
- `style` must be one of `brief`, `bullets`, `detailed`
- PDFs: max 50 pages
- Extracted text: max 50,000 characters

## Development

```bash
go build ./...     # compile
go vet ./...        # static checks
gofmt -l .           # formatting (no output = clean)
go mod tidy          # sync go.mod/go.sum
```

There are no unit tests yet; the validation, extraction, and Bedrock request
building logic in `internal/service` is pure and straightforward to unit
test if coverage is needed later.
