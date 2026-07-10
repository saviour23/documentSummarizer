# Document Summarizer

An AI-powered document summarizer and Q&A tool built with AWS Bedrock, Angular, FastAPI, and pgvector.

Built as part of my public AI learning journey — just me and Claude figuring it out. 🚀

---

## What it does

Upload a `.txt` or `.pdf` file and:

- **Summarize** it instantly in 3 styles — **Brief** (3-5 sentences), **Bullets** (key points), or **Detailed** (2-3 paragraphs)
- **Chat** about the whole document, with full conversation history
- **Ask with RAG** — question the document using retrieval-augmented generation: only the most relevant chunks (via vector similarity search) are sent to the model, keeping answers cheap and grounded. Supports follow-up questions using conversation history, same as Chat

All three are streamed token-by-token as the model generates, not returned as one blocking response.

Powered by **Amazon Nova Micro** (summaries, chat, RAG answers) and **Amazon Titan Embeddings V2** (RAG retrieval) on AWS Bedrock, Sydney region.

---

## Stack

| Layer        | Tech                                                    |
| ------------ | ------------------------------------------------------- |
| Frontend     | Angular 21 + SCSS                                       |
| Backend      | FastAPI (Python)                                        |
| Vector store | PostgreSQL + pgvector                                   |
| AI models    | Amazon Nova Micro + Titan Embeddings V2 via AWS Bedrock |
| Safety       | AWS Bedrock Guardrails                                  |
| Region       | ap-southeast-2 (Sydney)                                 |

---

## AWS Guardrails

This app uses AWS Bedrock Guardrails to protect every Nova Micro request:

- **Content filters** — blocks hate, violence, and harmful content (set to High)
- **Prompt attack protection** — stops prompt injection attempts
- **PII redaction** — anonymizes names, emails, and phone numbers in summaries
- **Denied topics** — refuses requests for illegal advice

---

## Cost

Both models are among the cheapest on Bedrock:

- Nova Micro: **$0.035 per 1M input tokens** — summarizing a 10-page document costs less than **$0.001**
- Titan Embeddings V2: a similarly small per-document cost to embed and store chunks for RAG

---

## Local Setup

### Prerequisites

- Python 3.8+
- Node.js 18+
- Docker (for the pgvector database)
- AWS account with Bedrock access (ap-southeast-2)
- AWS CLI configured locally

### 1. Configure AWS credentials

```bash
aws configure
# AWS Access Key ID: [your key]
# AWS Secret Access Key: [your secret]
# Default region: ap-southeast-2
# Output format: json
```

> ⚠️ Never hardcode credentials in the code. Always use `aws configure` or environment variables.

Your IAM user/role needs Bedrock permissions on **both** models used by this app:

- `bedrock:InvokeModel` + `bedrock:InvokeModelWithResponseStream` on the Nova Micro model ARN
- `bedrock:InvokeModel` on the Titan Embeddings V2 model ARN (embeddings don't stream, so no `InvokeModelWithResponseStream` needed there)
- `bedrock:ApplyGuardrail` on your guardrail ARN

Missing the Titan grant is easy to miss since Nova Micro summaries will work fine — only Q&A ("Ask with RAG") will fail.

### 2. Start the database

```bash
docker compose up -d
# Starts Postgres + pgvector on localhost:5432, initializes the document_chunks table automatically
```

### 3. Backend

```bash
cd backend
cp .env.example .env
# Edit .env and set GUARDRAIL_ID to your Bedrock Guardrail ID — required, the app won't start without it
pip install -r requirements.txt
uvicorn app.main:app --reload
# Running at http://localhost:8000
# API docs at http://localhost:8000/docs
```

### 4. Frontend

```bash
cd frontend
npm install
ng serve
# Running at http://localhost:4200
```

---

## Project Structure

```
documentSummarizer/
├── docker-compose.yml        # pgvector/Postgres container
├── backend/
│   ├── app/
│   │   ├── main.py           # FastAPI app factory + CORS + request logging middleware
│   │   ├── config.py         # Settings (AWS, DB, models) — overridable via .env
│   │   ├── api/routes/
│   │   │   ├── health.py     # GET /health
│   │   │   ├── summarize.py  # /summarize, /summarize-stream, /chat-stream
│   │   │   └── ask.py        # /ask — RAG Q&A
│   │   ├── services/
│   │   │   ├── bedrock.py    # Nova Micro calls (summary, chat, RAG answer streaming)
│   │   │   ├── embedding.py  # Titan Embeddings V2 calls
│   │   │   ├── rag.py        # chunking, ingestion, pgvector similarity search
│   │   │   └── validation.py # file/style/size validation
│   │   └── schemas/          # Pydantic response models
│   ├── db/init.sql           # pgvector extension + document_chunks table + index
│   └── requirements.txt
├── frontend/
│   └── src/app/
│       ├── components/summarizer/   # UI: upload, summary, chat, RAG Q&A
│       ├── services/                # API calls (fetch-based SSE streaming)
│       └── models/                  # TypeScript interfaces
└── README.md
```

`backendGo/` also exists in this repo but isn't part of the active app — the functional implementation is the Python backend + Angular frontend above.

---

## Author

Learning AI in public — follow along on [LinkedIn](https://www.linkedin.com/in/neeraj-negi-a58a5320/)
