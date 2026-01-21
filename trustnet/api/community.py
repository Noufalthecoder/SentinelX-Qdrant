from fastapi import APIRouter
from schemas.models import CommunityReport

router = APIRouter()
COMMUNITY_DATA = []

@router.post("/report")
def report_scam(report: CommunityReport):
    COMMUNITY_DATA.append(report.dict())
    return {"status": "reported", "total_reports": len(COMMUNITY_DATA)}

@router.get("/feed")
def get_feed():
    return COMMUNITY_DATA
