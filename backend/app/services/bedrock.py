import json
import logging
from typing import AsyncGenerator, List

import boto3

from app.config import settings

logger = logging.getLogger(__name__)

_STYLE_PROMPTS = {
    "brief":    "Summarize the following text in 3-5 concise sentences.",
    "bullets":  "Summarize the following text as a bullet point list of key points.",
    "detailed": "Write a detailed summary of the following text in 2-3 paragraphs.",
}

_client = boto3.client("bedrock-runtime", region_name=settings.bedrock_region)


def _build_body(text: str, style: str) -> str:
    prompt = _STYLE_PROMPTS.get(style, _STYLE_PROMPTS["brief"])
    return json.dumps({
        "messages": [
            {"role": "user", "content": [{"text": f"{prompt}\n\n---\n\n{text}"}]}
        ]
    })


def get_summary(text: str, style: str) -> str:
    logger.info("Invoking Bedrock style=%s text_length=%d", style, len(text))
    try:
        response = _client.invoke_model(
            modelId=settings.bedrock_model_id,
            guardrailIdentifier=settings.guardrail_id,
            guardrailVersion=settings.guardrail_version,
            body=_build_body(text, style),
        )
    except Exception:
        logger.exception("Bedrock invoke_model failed")
        raise
    result = json.loads(response["body"].read())
    return result["output"]["message"]["content"][0]["text"]


async def stream_rag_answer(chunks: List[str], question: str, history: list = None) -> AsyncGenerator[str, None]:
    """
    Answer a question using only the retrieved document chunks (RAG).

    Sends retrieved chunks as context — NOT the full document.
    This keeps token usage low and answers grounded in the document.

    Prior conversation turns (history) are included so follow-up questions
    ("what about the second one?") can be resolved using earlier answers.
    Note: retrieval itself (search_chunks) only embeds the current question,
    so retrieval quality for follow-ups depends on the chunks found for that
    question alone.
    """
    context = "\n\n---\n\n".join(chunks)
    history = history or []

    messages = [
        {"role": "user", "content": [{"text": (
            "You are answering questions about a document. "
            "Use ONLY the following excerpts from the document to answer. "
            "If the answer is not found in the excerpts, say so clearly.\n\n"
            f"Document excerpts:\n{context}"
        )}]},
        {"role": "assistant", "content": [{"text": "Understood. I'll answer using only these excerpts."}]},
    ]
    for msg in history:
        messages.append({"role": msg["role"], "content": [{"text": msg["content"]}]})
    messages.append({"role": "user", "content": [{"text": question}]})

    body = json.dumps({"messages": messages})

    logger.info(
        "RAG answer: %d chunks, question_length=%d, history_turns=%d",
        len(chunks), len(question), len(history),
    )

    try:
        response = _client.invoke_model_with_response_stream(
            modelId=settings.bedrock_model_id,
            guardrailIdentifier=settings.guardrail_id,
            guardrailVersion=settings.guardrail_version,
            body=body,
        )
    except Exception as exc:
        logger.exception("Bedrock RAG stream failed: %s", exc)
        yield f"data: {json.dumps({'error': 'Failed to generate answer. Please try again.'})}\n\n"
        return

    for event in response.get("body"):
        chunk = event.get("chunk")
        if not chunk:
            continue
        data = json.loads(chunk.get("bytes").decode())
        if "contentBlockDelta" in data:
            delta = data["contentBlockDelta"]["delta"].get("text", "")
            if delta:
                yield f"data: {json.dumps({'text': delta})}\n\n"

    yield "data: [DONE]\n\n"


async def stream_chat(text: str, question: str, history: list) -> AsyncGenerator[str, None]:
    logger.info("Streaming Bedrock chat question_length=%d history_turns=%d", len(question), len(history))
    messages = [
        {"role": "user", "content": [{"text": f"I have a document for you to analyze:\n\n---\n{text}\n---\n\nPlease answer questions about this document only. If the answer is not found in the document, say so."}]},
        {"role": "assistant", "content": [{"text": "I've read the document and I'm ready to answer your questions."}]},
    ]
    for msg in history:
        messages.append({"role": msg["role"], "content": [{"text": msg["content"]}]})
    messages.append({"role": "user", "content": [{"text": question}]})

    body = json.dumps({"messages": messages})

    try:
        response = _client.invoke_model_with_response_stream(
            modelId=settings.bedrock_model_id,
            guardrailIdentifier=settings.guardrail_id,
            guardrailVersion=settings.guardrail_version,
            body=body,
        )
    except Exception as exc:
        logger.exception("Bedrock chat stream failed: %s", exc)
        yield f"data: {json.dumps({'error': 'Failed to generate response. Please try again.'})}\n\n"
        return

    for event in response.get("body"):
        chunk = event.get("chunk")
        if not chunk:
            continue
        data = json.loads(chunk.get("bytes").decode())
        if "contentBlockDelta" in data:
            delta = data["contentBlockDelta"]["delta"].get("text", "")
            if delta:
                yield f"data: {json.dumps({'text': delta})}\n\n"

    yield "data: [DONE]\n\n"


async def stream_summary(text: str, style: str) -> AsyncGenerator[str, None]:
    logger.info("Streaming Bedrock style=%s text_length=%d", style, len(text))
    try:
        response = _client.invoke_model_with_response_stream(
            modelId=settings.bedrock_model_id,
            guardrailIdentifier=settings.guardrail_id,
            guardrailVersion=settings.guardrail_version,
            body=_build_body(text, style),
        )
    except Exception as exc:
        logger.exception("Bedrock invoke_model_with_response_stream failed: %s", exc)
        yield f"data: {json.dumps({'error': 'Failed to generate summary. Please try again.'})}\n\n"
        return

    for event in response.get("body"):
        chunk = event.get("chunk")
        if not chunk:
            continue
        data = json.loads(chunk.get("bytes").decode())
        if "contentBlockDelta" in data:
            delta = data["contentBlockDelta"]["delta"].get("text", "")
            if delta:
                yield f"data: {json.dumps({'text': delta})}\n\n"

    yield "data: [DONE]\n\n"
