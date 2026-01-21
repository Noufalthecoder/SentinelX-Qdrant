def calculate_final_risk(qdrant_hits, icd_score, reputation):
    similarity_score = (
        qdrant_hits[0]["score"] * 100 if qdrant_hits else 40
    )

    risk = (
        0.35 * similarity_score +
        0.30 * icd_score +
        0.20 * (80 if reputation["blacklist_hits"] > 0 else 40) +
        0.15 * reputation["abuse_reports"]
    )

    return min(round(risk), 98)
