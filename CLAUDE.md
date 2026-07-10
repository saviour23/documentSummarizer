# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

`backendGo/` exists in this repo but is not part of the active implementation — do not modify it unless explicitly asked. The functional app is the Python backend (`backend/`) and Angular frontend (`frontend/`).

## Commands

### Database (pgvector, run from repo root)
```bash
docker compose up -d                  # starts Postgres + pgvector on localhost:5432, runs backend/db/init.sql on first boot
```

### Backend (run from `backend/`)
```bash
pip install -r requirements.txt
uvicorn app.main:app --reload --log-level debug   # dev server at http://localhost:8000, debug logging + FastAPI debug=True
# API explorer: http://localhost:8000/docs
```

### Frontend (run from `frontend/`)
```bash
npm install
ng serve                              # dev server at http://localhost:4200
ng build --configuration production   # production build
```

## Architecture

### Backend
FastAPI app structured as a Python package under `backend/app/`:

- **`main.py`** — `create_app()` factory: `FastAPI(debug=True)`, CORS middleware, and an `http` middleware (`log_requests`) that logs `Request received: METHOD path` and `Response sent: METHOD path status=N duration=Xms` at DEBUG level for every call. Root logging level is `DEBUG`.
- **`config.py`** — `pydantic-settings` `Settings` class; all config lives here and can be overridden via `.env` or environment variables: `BEDROCK_MODEL_ID`, `BEDROCK_REGION`, `GUARDRAIL_ID`, `GUARDRAIL_VERSION`, `ALLOWED_ORIGINS`, `DATABASE_URL`, `EMBEDDING_MODEL_ID`. `GUARDRAIL_ID` has **no default** — it's a required field, so the app fails fast at import time with a Pydantic `ValidationError` if `backend/.env` (gitignored, copy from `.env.example`) is missing or doesn't set it. Every other field has a working default
- **`api/routes/health.py`** — `GET /health`, static `{"status": "ok"}` (does not check DB/Bedrock connectivity)
- **`api/routes/summarize.py`** — three endpoints sharing `_prepare()` (validation + text extraction):
  - `POST /summarize` — blocking JSON response (kept for API completeness; not called by the frontend UI)
  - `POST /summarize-stream` — SSE summary stream. Also calls `ingest_document()` to chunk + embed + store the document in pgvector *before* streaming starts, so Q&A becomes available once the summary finishes. Ingestion failure is caught, logged server-side, and does **not** fail the summary — the frontend gets no signal that RAG is unavailable for that document
  - `POST /chat-stream` — SSE chat that sends the model the **entire document text** plus full conversation history every call (no chunking/retrieval)
- **`api/routes/ask.py`** — `POST /ask`, RAG Q&A on a previously-ingested document. Body: `{filename, question, history: [{role, content}]}`. Looks up top-4 similar chunks via `search_chunks()`, streams an answer grounded in those chunks via `stream_rag_answer()`. Returns 404 if no chunks exist for `filename` (i.e. it was never ingested, or ingestion failed)
- **`services/bedrock.py`** — boto3 `bedrock-runtime` client, all calls pass `guardrailIdentifier`/`guardrailVersion`:
  - `get_summary()` — blocking `invoke_model`
  - `stream_summary()`, `stream_chat()`, `stream_rag_answer()` — async generators using `invoke_model_with_response_stream`, yielding SSE `data:` lines ending with `data: [DONE]`. Errors are logged server-side; only a generic message is yielded to the client
  - `stream_rag_answer(chunks, question, history)` — prompt puts the retrieved excerpts + "answer only from these" instruction as the first user/assistant turn, then replays `history`, then the new question — same multi-turn pattern as `stream_chat`. Note: retrieval (`search_chunks`) only embeds the *current* question, not the history, so chunk retrieval for elliptical follow-ups depends on that single question alone
- **`services/embedding.py`** — `get_embedding(text)` calls Titan Embeddings V2 (`amazon.titan-embed-text-v2:0`) via `invoke_model`, returns a 1024-dim `List[float]`
- **`services/rag.py`** — pgvector chunking/ingestion/search, using `psycopg2` + `pgvector.psycopg2.register_vector`:
  - `_split_into_chunks()` — ~1000-char chunks with 100-char overlap
  - `ingest_document(filename, text)` — deletes existing chunks for `filename` then inserts freshly embedded chunks, all in one transaction (so a re-upload of the same filename replaces rather than accumulates, and a failed ingestion rolls back cleanly without corrupting prior data)
  - `search_chunks(filename, question)` — embeds the question, `ORDER BY embedding <=> %s::vector LIMIT 4`. **The `::vector` cast is required** — passing a raw Python list without it makes Postgres resolve the parameter as `numeric[]`, which has no `<=>` operator against `vector`, and the query throws `UndefinedFunction`
  - New DB connection opened and closed per call — no connection pooling
- **`services/validation.py`** — `ValidationService` class: file extension, 5 MB size cap, PDF magic bytes, ≤50 pages, style enum, ≤50k character text length
- **`schemas/summary.py`** — `SummaryResponse` Pydantic model

AWS: region `ap-southeast-2`, Bedrock Guardrails on every Nova Micro call. The IAM user needs `bedrock:InvokeModel` + `bedrock:InvokeModelWithResponseStream` on the Nova Micro ARN, **and separately** `bedrock:InvokeModel` on the `amazon.titan-embed-text-v2:0` ARN (embeddings never stream, so no `InvokeModelWithResponseStream` needed for that model). Missing the Titan grant surfaces as an unhandled `AccessDeniedException` — a raw non-JSON 500 from `/ask` or a silently-logged ingestion failure from `/summarize-stream` — since neither route currently wraps these calls in a try/except that returns a clean error to the client.

Runtime is **Python 3.8** — do not use PEP 585 builtin generics (`list[str]`, `dict[str, int]`); use `typing.List`/`typing.Dict` instead, or the module fails to import entirely.

### Database
`docker-compose.yml` runs `pgvector/pgvector:pg16`, mounting `backend/db/init.sql` as first-boot init. That script enables the `vector` extension and creates `document_chunks` (`id, filename, chunk_index, chunk_text, embedding VECTOR(1024), created_at`) with an `ivfflat` cosine-similarity index. `filename` is the only document identity/key — no user or session scoping, so two uploads with the same filename overwrite each other's chunks (by design, per `ingest_document`'s delete-then-insert), and chunks persist indefinitely with no TTL or cleanup endpoint.

### Frontend
Angular 21 standalone app with SSR (`@angular/ssr`). Single feature: the summarizer.

- **`services/summarizer.service.ts`** — all streaming calls use the native `fetch` API with `ReadableStream` (not `HttpClient`, which doesn't support streaming), each wrapped in an `Observable<string>` emitting one string per SSE chunk, aborted via `AbortController` on unsubscribe, `isPlatformBrowser`-guarded to skip during SSR:
  - `summarize()` — blocking, unused by the UI
  - `summarizeStream(file, style)` → `POST /summarize-stream`
  - `chatStream(file, question, history)` → `POST /chat-stream`
  - `askQuestion(filename, question, history)` → `POST /ask`, JSON body `{filename, question, history}`
- **`models/summary.model.ts`** — `ChatMessage { role: 'user'|'assistant'; content: string }` shared by both Chat and RAG message lists
- **`components/summarizer/`**:
  - `onSubmit()` → `summarizeStream()`, appends chunks to `summary`, calls `detectChanges()` per chunk
  - `onSendQuestion()` → `chatStream()`, pushes user + placeholder-assistant `ChatMessage` onto `chatMessages`, streams into the assistant entry
  - `onAskRag()` → `askQuestion()`, same pattern onto `ragMessages` (RAG Q&A is now a running conversation like Chat, not a single overwritten answer) — sends `[...ragMessages]` as `history` before pushing the new turn
  - `formattedSummary` / `formatRagMessage` getters — sanitize + reformat model output (`formatRagMessage` also converts `\n`→`<br>` and `**bold**`→`<strong>`, since RAG/chat answers aren't otherwise rendered as markdown)
  - `onReset()` clears summary, chat, and RAG state together; `onResetChat()`/`onResetRag()` clear just their own section
  - A blinking `▌` cursor (`.streaming-cursor`) shows on the in-progress message/summary while loading
- **`environments/`** — `apiUrl` is `http://localhost:8000` in dev (`environment.ts`), `https://your-api-domain.com` in prod (`environment.prod.ts`)
- `appConfig` uses `provideHttpClient(withFetch())` — required for SSR compatibility

### SSE wire format
All three streaming endpoints (`/summarize-stream`, `/chat-stream`, `/ask`) yield `data: {"text": "..."}\n\n` per chunk, `data: [DONE]\n\n` on completion, `data: {"error": "..."}\n\n` on failure. The frontend parses this identically in each `ReadableStream` loop. Chunk granularity is whatever Bedrock's `contentBlockDelta` events happen to batch (observed: roughly 1-6 words per event) — not single-token streaming.
