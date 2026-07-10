import io
import json
import logging

from fastapi import APIRouter, File, Form, HTTPException, UploadFile
from fastapi.responses import StreamingResponse
from pypdf import PdfReader

from app.schemas.summary import SummaryResponse
from app.services.bedrock import get_summary, stream_chat, stream_summary
from app.services.rag import ingest_document
from app.services.validation import ValidationService

router = APIRouter()
logger = logging.getLogger(__name__)
_validator = ValidationService()


def _extract_text(filename: str, contents: bytes) -> str:
    if filename.lower().endswith(".pdf"):
        reader = PdfReader(io.BytesIO(contents))
        text = "\n".join(page.extract_text() or "" for page in reader.pages)
        logger.info("Extracted PDF text filename=%s pages=%d", filename, len(reader.pages))
        return text
    return contents.decode("utf-8")


def _prepare(filename: str, contents: bytes, style: str) -> str:
    _validator.validate_file(filename, contents, style)
    try:
        text = _extract_text(filename, contents)
    except Exception:
        logger.exception("Text extraction failed for %s", filename)
        raise HTTPException(status_code=400, detail="Could not read file. Make sure it is a valid PDF or text file.")
    if not text.strip():
        raise HTTPException(status_code=400, detail="File is empty or contains no extractable text.")
    _validator.validate_text_length(filename, text)
    return text


@router.post("/summarize", response_model=SummaryResponse)
async def summarize(
    file: UploadFile = File(...),
    style: str = Form("brief"),
):
    logger.info("POST /summarize filename=%s style=%s", file.filename, style)
    contents = await file.read()
    text = _prepare(file.filename, contents, style)
    summary = get_summary(text, style)
    logger.info("Completed /summarize filename=%s summary_length=%d", file.filename, len(summary))
    return SummaryResponse(filename=file.filename, style=style, summary=summary)


@router.post("/chat-stream")
async def chat_stream(
    file: UploadFile = File(...),
    question: str = Form(...),
    history: str = Form("[]"),
):
    logger.info("POST /chat-stream filename=%s question_length=%d", file.filename, len(question))
    contents = await file.read()
    text = _prepare(file.filename, contents, "brief")
    try:
        history_data = json.loads(history)
    except json.JSONDecodeError:
        history_data = []
    return StreamingResponse(
        stream_chat(text, question, history_data),
        media_type="text/event-stream",
        headers={"Cache-Control": "no-cache", "X-Accel-Buffering": "no"},
    )


@router.post("/summarize-stream")
async def summarize_stream(
    file: UploadFile = File(...),
    style: str = Form("brief"),
):
    logger.info("POST /summarize-stream filename=%s style=%s", file.filename, style)
    contents = await file.read()
    text = _prepare(file.filename, contents, style)

    # Ingest document into pgvector so the user can ask questions after summarizing
    try:
        chunk_count = ingest_document(file.filename, text)
        logger.info("Ingested %d chunks for RAG: filename=%s", chunk_count, file.filename)
    except Exception:
        # Don't fail the summary if ingestion fails — log and continue
        logger.exception("RAG ingestion failed for %s — Q&A will not be available", file.filename)

    return StreamingResponse(
        stream_summary(text, style),
        media_type="text/event-stream",
        headers={"Cache-Control": "no-cache", "X-Accel-Buffering": "no"},
    )
