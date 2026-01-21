from fastapi import APIRouter
from schemas.models import AnalyzeRequest
from services.qdrant_service import search_vector
from services.icd_service import detect_intent_camouflage
from services.reputation import check_reputation
from services.reasoning import calculate_final_risk
from config import COLLECTIONS

router = APIRouter()

@router.post("/")
def analyze(request: AnalyzeRequest):
    collection = COLLECTIONS.get(request.type, COLLECTIONS["links"])

    qdrant_hits = search_vector(collection, request.input)
    icd_score = detect_intent_camouflage(request.input)
    reputation = check_reputation(request.input)

    final_risk = calculate_final_risk(
        qdrant_hits, icd_score, reputation
    )

    return {
        "risk_score": final_risk,
        "qdrant_matches": qdrant_hits[:3],
        "icd_score": icd_score,
        "reputation": reputation,
        "actions": [
            "Report to National Cyber Crime Portal (1930)",
            "Do not enter OTP or PIN",
            "Verify using official app or website"
        ]
    }
