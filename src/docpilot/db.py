"""SQLAlchemy models and session helpers for DocPilot.

The tables here mirror ``migrations/001_init.sql`` (PostgreSQL + pgvector),
which remains the source of truth for the schema. This module does not
create the pgvector-specific schema (extension/index); apply the migration
to the database before using these models against PostgreSQL.
"""

import os
import uuid
from collections.abc import Iterator, Sequence
from datetime import UTC, datetime

from pgvector.sqlalchemy import Vector
from sqlalchemy import (
    BigInteger,
    DateTime,
    ForeignKey,
    Index,
    Integer,
    Text,
    create_engine,
    func,
)
from sqlalchemy.orm import (
    DeclarativeBase,
    Mapped,
    Session,
    mapped_column,
    relationship,
    sessionmaker,
)

DEFAULT_DATABASE_URL = (
    "postgresql+psycopg://docpilot:docpilot_password@localhost:5432/docpilot"
)


def get_database_url() -> str:
    return os.getenv("DATABASE_URL", DEFAULT_DATABASE_URL)


def _utcnow() -> datetime:
    return datetime.now(UTC)


engine = create_engine(get_database_url(), pool_pre_ping=True)
SessionLocal = sessionmaker(bind=engine, autoflush=False, expire_on_commit=False)


class Base(DeclarativeBase):
    pass


class Document(Base):
    __tablename__ = "documents"

    id: Mapped[str] = mapped_column(
        Text, primary_key=True, default=lambda: str(uuid.uuid4())
    )
    filename: Mapped[str] = mapped_column(Text, nullable=False)
    doc_type: Mapped[str] = mapped_column(Text, nullable=False, default="subject_42")
    storage_path: Mapped[str] = mapped_column(Text, nullable=False)
    # "extracted": text/chunks are stored, embeddings (Phase 4+) not yet.
    status: Mapped[str] = mapped_column(Text, nullable=False, default="extracted")
    error_message: Mapped[str] = mapped_column(Text, nullable=False, default="")
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True),
        nullable=False,
        default=_utcnow,
        server_default=func.now(),
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True),
        nullable=False,
        default=_utcnow,
        onupdate=_utcnow,
        server_default=func.now(),
    )

    chunks: Mapped[list[DocumentChunk]] = relationship(
        back_populates="document", cascade="all, delete-orphan"
    )


class DocumentChunk(Base):
    __tablename__ = "document_chunks"
    __table_args__ = (Index("idx_document_chunks_doc_id", "document_id"),)

    # BIGSERIAL on PostgreSQL (matching the migration); INTEGER on SQLite,
    # whose autoincrement only works for INTEGER PRIMARY KEY.
    id: Mapped[int] = mapped_column(
        BigInteger().with_variant(Integer, "sqlite"),
        primary_key=True,
        autoincrement=True,
    )
    document_id: Mapped[str] = mapped_column(
        ForeignKey("documents.id", ondelete="CASCADE"), nullable=False
    )
    chunk_index: Mapped[int] = mapped_column(nullable=False)
    page_number: Mapped[int] = mapped_column(nullable=False)
    section: Mapped[str] = mapped_column(Text, nullable=False, default="")
    content: Mapped[str] = mapped_column(Text, nullable=False)
    # Filled in when embeddings are added (Phase 4+); NULL until then.
    embedding: Mapped[list[float] | None] = mapped_column(Vector(1536), nullable=True)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True),
        nullable=False,
        default=_utcnow,
        server_default=func.now(),
    )

    document: Mapped[Document] = relationship(back_populates="chunks")


def get_db() -> Iterator[Session]:
    """FastAPI dependency yielding a scoped database session."""
    with SessionLocal() as session:
        yield session


def save_document(
    session: Session,
    *,
    filename: str,
    storage_path: str,
    page_chunks: Sequence[tuple[int, str]],
) -> Document:
    """Persist a Document and its ``(page_number, content)`` chunks.

    The caller owns the transaction (commit/rollback on ``session``).
    Embeddings are left NULL until the embedding phase runs.
    """
    document = Document(filename=filename, storage_path=storage_path)
    for chunk_index, (page_number, content) in enumerate(page_chunks):
        document.chunks.append(
            DocumentChunk(
                chunk_index=chunk_index,
                page_number=page_number,
                content=content,
            )
        )
    session.add(document)
    session.flush()
    return document
