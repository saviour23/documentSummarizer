import io
import logging
from fastapi import HTTPException
from pypdf import PdfReader

logger = logging.getLogger(__name__)

ALLOWED_EXTENSIONS = {".txt", ".pdf"}
VALID_STYLES = {"brief", "bullets", "detailed"}
MAX_FILE_BYTES = 5 * 1024 * 1024
MAX_TEXT_CHARS = 50_000
MAX_PDF_PAGES = 50


class ValidationService:

    def validate_extension(self, filename: str) -> None:
        ext = "." + filename.rsplit(".", 1)[-1].lower() if "." in filename else ""
        if ext not in ALLOWED_EXTENSIONS:
            logger.warning("Rejected unsupported extension: %s", filename)
            raise HTTPException(
                status_code=400,
                detail=f"Unsupported file type. Only {', '.join(sorted(ALLOWED_EXTENSIONS))} files are accepted.",
            )

    def validate_file_size(self, filename: str, contents: bytes) -> None:
        if len(contents) > MAX_FILE_BYTES:
            size_mb = len(contents) / (1024 * 1024)
            logger.warning("Rejected oversized file: %s (%.1f MB)", filename, size_mb)
            raise HTTPException(
                status_code=413,
                detail=f"File too large ({size_mb:.1f} MB). Maximum allowed size is 5 MB.",
            )

    def validate_mime(self, filename: str, contents: bytes) -> None:
        if filename.lower().endswith(".pdf") and not contents.startswith(b"%PDF"):
            logger.warning("Rejected invalid PDF signature: %s", filename)
            raise HTTPException(status_code=400, detail="File does not appear to be a valid PDF.")

    def validate_style(self, style: str) -> None:
        if style not in VALID_STYLES:
            logger.warning("Rejected invalid style: %r", style)
            raise HTTPException(
                status_code=400,
                detail=f"Invalid style '{style}'. Allowed values: {', '.join(sorted(VALID_STYLES))}.",
            )

    def validate_pdf_pages(self, filename: str, contents: bytes) -> None:
        reader = PdfReader(io.BytesIO(contents))
        if len(reader.pages) > MAX_PDF_PAGES:
            logger.warning("Rejected PDF with %d pages: %s", len(reader.pages), filename)
            raise HTTPException(
                status_code=400,
                detail=f"PDF has too many pages ({len(reader.pages)}). Maximum is {MAX_PDF_PAGES}.",
            )

    def validate_text_length(self, filename: str, text: str) -> None:
        if len(text) > MAX_TEXT_CHARS:
            logger.warning("Rejected text exceeding limit: %s (%d chars)", filename, len(text))
            raise HTTPException(
                status_code=400,
                detail=f"Document too long ({len(text):,} chars). Maximum is {MAX_TEXT_CHARS:,}.",
            )

    def validate_file(self, filename: str, contents: bytes, style: str) -> None:
        self.validate_extension(filename)
        self.validate_file_size(filename, contents)
        self.validate_mime(filename, contents)
        self.validate_style(style)
        if filename.lower().endswith(".pdf"):
            self.validate_pdf_pages(filename, contents)
