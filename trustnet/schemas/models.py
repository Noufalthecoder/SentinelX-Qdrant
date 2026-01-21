from pydantic import BaseModel
from typing import Optional

class AnalyzeRequest(BaseModel):
    input: str
    type: str  # link | message | agreement | qr | image

class CommunityReport(BaseModel):
    title: str
    description: str
    category: str
    city: str
