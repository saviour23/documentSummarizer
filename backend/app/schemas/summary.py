from pydantic import BaseModel


class SummaryResponse(BaseModel):
    filename: str
    style: str
    summary: str
