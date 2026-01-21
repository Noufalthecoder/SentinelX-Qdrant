from qdrant_client import QdrantClient
from qdrant_client.http import models
from config import QDRANT_URL, VECTOR_SIZE, COLLECTIONS
from services.embed import generate_embedding
import uuid

client = QdrantClient(url=QDRANT_URL)

def init_qdrant():
    for name in COLLECTIONS.values():
        client.recreate_collection(
            collection_name=name,
            vectors_config=models.VectorParams(
                size=VECTOR_SIZE,
                distance=models.Distance.COSINE
            )
        )

def store_vector(collection: str, text: str, payload: dict):
    vector = generate_embedding(text)
    client.upsert(
        collection_name=collection,
        points=[
            models.PointStruct(
                id=str(uuid.uuid4()),
                vector=vector,
                payload=payload
            )
        ]
    )

def search_vector(collection: str, text: str, limit: int = 5):
    vector = generate_embedding(text)
    results = client.search(
        collection_name=collection,
        query_vector=vector,
        limit=limit
    )
    return [
        {"score": r.score, "payload": r.payload}
        for r in results
    ]
