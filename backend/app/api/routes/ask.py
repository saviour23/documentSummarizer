"""
/ask endpoint — RAG-powered Q&A on an uploaded document.

Flow:
  1. Receive filename + question from frontend
  2. Embed the question (Titan Embeddings via Bedrock)
  3. Find the top-4 most relevant chunks from pgvector
  4. Send chunks + question to Nova Micro (streaming)
  5. Stream the answer back to the frontend as SSE
"""

import logging
from typing import List

from fastapi import APIRouter, HTTPException
from fastapi.responses import StreamingResponse
from pydantic import BaseModel

from app.services.bedrock import stream_rag_answer
from app.services.rag import search_chunks

logger = logging.getLogger(__name__)

router = APIRouter()


class HistoryMessage(BaseModel):
    role: str
    content: str


class AskRequest(BaseModel):
    filename: str
    question: str
    history: List[HistoryMessage] = []


@router.post("/ask")
async def ask(request: AskRequest):
    """
    Answer a question about a previously uploaded document using RAG.

    The document must have been ingested first via POST /summarize-stream.
    Returns a streaming SSE response.
    """
    if not request.question.strip():
        raise HTTPException(status_code=400, detail="Question cannot be empty.")

    if not request.filename.strip():
        raise HTTPException(status_code=400, detail="Filename is required.")

    logger.info("RAG ask: filename=%s question=%s", request.filename, request.question[:80])

    # Step 1: find relevant chunks from pgvector
    chunks = search_chunks(filename=request.filename, question=request.question)

    if not chunks:
        raise HTTPException(
            status_code=404,
            detail="No document chunks found. Please upload and summarize the document first.",
        )

    # Step 2: stream the answer from Nova Micro, with prior turns for conversational context
    history = [{"role": m.role, "content": m.content} for m in request.history]
    return StreamingResponse(
        stream_rag_answer(chunks=chunks, question=request.question, history=history),
        media_type="text/event-stream",
        headers={
            "Cache-Control": "no-cache",
            "X-Accel-Buffering": "no",
        },
    )
