def detect_intent_camouflage(text: str) -> int:
    indicators = [
        "auto debit",
        "recurring",
        "immediately",
        "limited time",
        "agree to continue",
        "non refundable"
    ]

    score = 20
    lowered = text.lower()

    for word in indicators:
        if word in lowered:
            score += 15

    return min(score, 95)
