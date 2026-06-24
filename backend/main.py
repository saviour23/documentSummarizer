import boto3
import json
import logging
import io
from fastapi import FastAPI, UploadFile, File, Form, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pypdf import PdfReader
from validation import ValidationService

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(name)s: %(message)s"
)
logger = logging.getLogger("document_summarizer")

# -------------------------------------------------------
# 1. Create the FastAPI app
#    This is the core of your backend.
#    Think of it as "starting up the kitchen".
# -------------------------------------------------------
app = FastAPI(title="Document Summarizer API")

# -------------------------------------------------------
# 2. CORS Middleware
#    CORS = Cross-Origin Resource Sharing.
#    By default, browsers BLOCK requests from one address
#    (Angular at localhost:4200) to another (FastAPI at
#    localhost:8000). This middleware tells FastAPI to
#    ALLOW those requests.
#    Without this, Angular can never talk to your backend.
# -------------------------------------------------------
app.add_middleware(
    CORSMiddleware,
    allow_origins=["http://localhost:4200"],  # Angular's address
    allow_methods=["*"],                       # Allow GET, POST, etc.
    allow_headers=["*"],                       # Allow all headers
)

# -------------------------------------------------------
# 3. AWS Bedrock client
#    Same as before — connects to Bedrock in Sydney.
# -------------------------------------------------------
bedrock = boto3.client("bedrock-runtime", region_name="ap-southeast-2")
validator = ValidationService()

BEDROCK_MODEL_ID  = "amazon.nova-micro-v1:0"
GUARDRAIL_ID      = "1r4z684j8o4f"
GUARDRAIL_VERSION = "1"


# -------------------------------------------------------
# 4. Helper function: call Nova Micro
#    Takes text + style, returns a summary string.
#    This is the same logic from summarizer.py,
#    just wrapped in a reusable function.
# -------------------------------------------------------
def get_summary(text: str, style: str) -> str:
    style_prompts = {
        "brief":    "Summarize the following text in 3-5 concise sentences.",
        "bullets":  "Summarize the following text as a bullet point list of key points.",
        "detailed": "Write a detailed summary of the following text in 2-3 paragraphs."
    }

    prompt = style_prompts.get(style, style_prompts["brief"])

    logger.info("Calling Bedrock model style=%s text_length=%d guardrail_applied=true", style, len(text))
    try:
        response = bedrock.invoke_model(
            modelId=BEDROCK_MODEL_ID,
            guardrailIdentifier=GUARDRAIL_ID,
            guardrailVersion=GUARDRAIL_VERSION,
            body=json.dumps({
                "messages": [
                    {
                        "role": "user",
                        "content": [{"text": f"{prompt}\n\n---\n\n{text}"}]
                    }
                ]
            })
        )
    except Exception as e:
        logger.error("Bedrock invocation failed: %s", e)
        raise

    result = json.loads(response["body"].read())
    logger.info("Bedrock response received successfully")
    return result["output"]["message"]["content"][0]["text"]


# -------------------------------------------------------
# 5. Health check endpoint
#    GET /health
#    A simple endpoint to confirm the API is running.
#    Angular (or you) can hit this to verify the backend
#    is alive before doing anything else.
# -------------------------------------------------------
@app.get("/health")
def health():
    return {"status": "ok"}


# -------------------------------------------------------
# 6. Summarize endpoint — the main one
#    POST /summarize
#
#    Accepts:
#    - file: a .txt file uploaded from Angular
#    - style: "brief", "bullets", or "detailed"
#
#    Returns:
#    - the summary text as JSON
#
#    @app.post("/summarize") is a "decorator" — it tells
#    FastAPI: "when someone sends a POST request to
#    /summarize, run this function."
# -------------------------------------------------------
def extract_text(filename: str, contents: bytes) -> str:
    if filename.lower().endswith(".pdf"):
        reader = PdfReader(io.BytesIO(contents))
        text = "\n".join(page.extract_text() or "" for page in reader.pages)
        logger.info("Extracted text from PDF filename=%s pages=%d", filename, len(reader.pages))
        return text
    return contents.decode("utf-8")


@app.post("/summarize")
async def summarize(
    file: UploadFile = File(...),
    style: str = Form("brief")
):
    logger.info("Received /summarize request filename=%s style=%s", file.filename, style)

    contents = await file.read()
    validator.validate_file(file.filename, contents, style)

    try:
        text = extract_text(file.filename, contents)
    except Exception as e:
        logger.error("Failed to extract text from filename=%s: %s", file.filename, e)
        raise HTTPException(status_code=400, detail="Could not read file. Make sure it is a valid PDF or text file.")

    if not text.strip():
        logger.warning("Received empty file filename=%s", file.filename)
        return {"error": "File is empty or contains no extractable text."}

    validator.validate_text_length(file.filename, text)

    summary = get_summary(text, style)

    response = {
        "filename": file.filename,
        "style": style,
        "summary": summary
    }
    logger.info("Returning /summarize response filename=%s summary_length=%d", file.filename, len(summary))
    return response