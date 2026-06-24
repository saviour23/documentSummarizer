# Document Summarizer

An AI-powered document summarizer built with AWS Bedrock, Angular, and FastAPI.

Built as part of my public AI learning journey — just me and Claude figuring it out. 🚀

---

## What it does

Upload a `.txt` or `.pdf` file and get an instant AI summary in 3 styles:
- **Brief** — 3-5 sentences
- **Bullets** — key points as a list
- **Detailed** — 2-3 paragraph summary

Powered by **Amazon Nova Micro** on AWS Bedrock (Sydney region).

---

## Stack

| Layer | Tech |
|---|---|
| Frontend | Angular 21 + SCSS |
| Backend | FastAPI (Python) |
| AI Model | Amazon Nova Micro via AWS Bedrock |
| Safety | AWS Bedrock Guardrails |
| Region | ap-southeast-2 (Sydney) |

---

## AWS Guardrails

This app uses AWS Bedrock Guardrails to protect every request:

- **Content filters** — blocks hate, violence, and harmful content (set to High)
- **Prompt attack protection** — stops prompt injection attempts
- **PII redaction** — anonymizes names, emails, and phone numbers in summaries
- **Denied topics** — refuses requests for illegal advice

---

## Cost

Amazon Nova Micro is one of the cheapest models on Bedrock:
- **$0.035 per 1M input tokens**
- Summarizing a 10-page document costs less than **$0.001**

---

## Local Setup

### Prerequisites
- Python 3.8+
- Node.js 18+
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

### 2. Backend

```bash
cd backend
pip install -r requirements.txt
uvicorn main:app --reload
# Running at http://localhost:8000
# API docs at http://localhost:8000/docs
```

### 3. Frontend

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
├── backend/
│   ├── main.py              # FastAPI app — /health and /summarize endpoints
│   └── requirements.txt
├── frontend/
│   └── src/app/
│       ├── components/summarizer/   # UI component
│       ├── services/                # API calls
│       └── models/                  # TypeScript interfaces
└── README.md
```

---

## Author

Learning AI in public — follow along on [LinkedIn](https://www.linkedin.com/in/YOUR_PROFILE)
