"""
Embedding service — converts text to vectors using AWS Bedrock Titan Embeddings V2.

Each call returns a list of 1024 floats representing the semantic meaning of the text.
Used for both storing document chunks and searching with a user's question.
"""

import json
import logging
from typing import List

import boto3

from app.config import settings

logger = logging.getLogger(__name__)

_client = boto3.client("bedrock-runtime", region_name=settings.bedrock_region)


def get_embedding(text: str) -> List[float]:
    """
    Convert a piece of text into a 1024-dimension vector.

    Args:
        text: The text to embed (chunk or question).

    Returns:
        A list of 1024 floats.
    """
    body = json.dumps({"inputText": text})

    response = _client.invoke_model(
        modelId=settings.embedding_model_id,
        body=body,
        contentType="application/json",
        accept="application/json",
    )

    result = json.loads(response["body"].read())
    embedding = result["embedding"]

    logger.debug("Embedding generated: %d dimensions", len(embedding))
    return embedding
