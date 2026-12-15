from sqlalchemy import create_engine
from sqlalchemy.orm import Session

from docpilot.db import Base, Document, DocumentChunk, save_document


def _sqlite_session() -> Session:
    engine = create_engine("sqlite://")
    Base.metadata.create_all(engine)
    return Session(engine)


def test_models_mirror_migration_tables():
    assert set(Base.metadata.tables) == {"documents", "document_chunks"}
    assert "embedding" in Base.metadata.tables["document_chunks"].columns


def test_save_document_persists_document_and_page_chunks():
    session = _sqlite_session()

    document = save_document(
        session,
        filename="sample.pdf",
        storage_path="uploads/sample.pdf",
        page_chunks=[(1, "first chunk"), (1, "second chunk"), (2, "third chunk")],
    )
    session.commit()

    stored = session.get(Document, document.id)
    assert stored is not None
    assert stored.filename == "sample.pdf"
    assert stored.storage_path == "uploads/sample.pdf"
    assert stored.status == "extracted"

    chunks = session.query(DocumentChunk).order_by(DocumentChunk.chunk_index).all()
    assert [(c.chunk_index, c.page_number, c.content) for c in chunks] == [
        (0, 1, "first chunk"),
        (1, 1, "second chunk"),
        (2, 2, "third chunk"),
    ]
    # Embeddings are not computed yet (Phase 4+).
    assert all(c.embedding is None for c in chunks)
