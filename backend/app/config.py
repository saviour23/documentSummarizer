from typing import List

from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    bedrock_model_id: str = "amazon.nova-micro-v1:0"
    bedrock_region: str = "ap-southeast-2"
    guardrail_id: str
    guardrail_version: str = "1"
    allowed_origins: List[str] = ["http://localhost:4200"]

    # PostgreSQL + pgvector (overridable via .env)
    database_url: str = "postgresql://postgres:postgres@localhost:5432/documentsummarizer"
    embedding_model_id: str = "amazon.titan-embed-text-v2:0"

    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8", extra="ignore")


settings = Settings()
