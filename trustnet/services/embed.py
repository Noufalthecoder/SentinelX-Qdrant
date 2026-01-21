from sentence_transformers import SentenceTransformer
from config import EMBED_MODEL_NAME

_model = SentenceTransformer(EMBED_MODEL_NAME)

def generate_embedding(text: str) -> list:
    return _model.encode(text).tolist()
