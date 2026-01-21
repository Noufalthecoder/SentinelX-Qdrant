# Qdrant Configuration
QDRANT_URL = "http://localhost:6333"
VECTOR_SIZE = 384

# Embedding model
EMBED_MODEL_NAME = "sentence-transformers/all-MiniLM-L6-v2"

# Qdrant collections
COLLECTIONS = {
    "links": "scam_links",
    "messages": "message_templates",
    "agreements": "clause_genome",
    "ui": "ui_dark_patterns",
    "community": "community_reports"
}
