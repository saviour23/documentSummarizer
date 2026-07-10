"""
RAG service — handles chunking, storing, and searching document embeddings.

Flow:
  ingest_document()  — splits text into chunks, embeds each, stores in pgvector
  search_chunks()    — embeds a question, finds the top-N most similar chunks
"""

import logging
from typing import List

import psycopg2
from pgvector.psycopg2 import register_vector

from app.config import settings
from app.services.embedding import get_embedding

logger = logging.getLogger(__name__)

# How many characters per chunk (roughly 200-300 tokens)
CHUNK_SIZE = 1000
# How many characters to overlap between chunks (preserves context at boundaries)
CHUNK_OVERLAP = 100
# How many chunks to return when searching
TOP_K = 4


def _get_connection():
    """Create a new database connection."""
    conn = psycopg2.connect(settings.database_url)
    register_vector(conn)
    return conn


def _split_into_chunks(text: str) -> List[str]:
    """
    Split text into overlapping chunks of ~CHUNK_SIZE characters.

    Overlap ensures that sentences split across chunk boundaries
    are still captured in at least one chunk.
    """
    chunks = []
    start = 0

    while start < len(text):
        end = start + CHUNK_SIZE
        chunk = text[start:end].strip()
        if chunk:
            chunks.append(chunk)
        start += CHUNK_SIZE - CHUNK_OVERLAP

    logger.info("Split document into %d chunks", len(chunks))
    return chunks


def ingest_document(filename: str, text: str) -> int:
    """
    Chunk a document, embed each chunk, and store in pgvector.

    Deletes any existing chunks for this filename first so re-uploading
    the same file replaces the old data cleanly.

    Args:
        filename: The uploaded file's name (used as an identifier).
        text:     The full extracted text of the document.

    Returns:
        Number of chunks stored.
    """
    chunks = _split_into_chunks(text)
    conn = _get_connection()

    try:
        with conn.cursor() as cur:
            # Remove old chunks for this file so re-uploads are clean
            cur.execute("DELETE FROM document_chunks WHERE filename = %s", (filename,))

            for index, chunk_text in enumerate(chunks):
                embedding = get_embedding(chunk_text)
                cur.execute(
                    """
                    INSERT INTO document_chunks (filename, chunk_index, chunk_text, embedding)
                    VALUES (%s, %s, %s, %s)
                    """,
                    (filename, index, chunk_text, embedding),
                )

        conn.commit()
        logger.info("Ingested %d chunks for '%s'", len(chunks), filename)
        return len(chunks)

    finally:
        conn.close()


def search_chunks(filename: str, question: str) -> List[str]:
    """
    Find the most relevant chunks for a question using cosine similarity.

    Args:
        filename: Limit search to chunks from this document.
        question: The user's question.

    Returns:
        List of chunk texts, ordered by relevance (most relevant first).
    """
    question_embedding = get_embedding(question)
    conn = _get_connection()

    try:
        with conn.cursor() as cur:
            cur.execute(
                """
                SELECT chunk_text
                FROM document_chunks
                WHERE filename = %s
                ORDER BY embedding <=> %s::vector
                LIMIT %s
                """,
                (filename, question_embedding, TOP_K),
            )
            rows = cur.fetchall()

        chunks = [row[0] for row in rows]
        logger.info("Found %d relevant chunks for question", len(chunks))
        return chunks

    finally:
        conn.close()
