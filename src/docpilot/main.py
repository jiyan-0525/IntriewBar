import os
from pathlib import Path

from fastapi import FastAPI, File, UploadFile

from docpilot.db import SessionLocal, save_document
from docpilot.services.pdf_service import extract_page_chunks

app = FastAPI()

UPLOAD_DIR = Path("uploads")
UPLOAD_DIR.mkdir(exist_ok=True)


@app.get("/")
def root():
    return {"message": "DocPilot API is running"}


@app.get("/healthz")
def healthz():
    return {"status": "ok"}


@app.post("/upload")
async def upload_pdf(file: UploadFile = File(...)):
    filepath = UPLOAD_DIR / file.filename

    with open(filepath, "wb") as f:
        f.write(await file.read())

    pages, text, page_chunks = extract_page_chunks(str(filepath))

    # Persist document + chunks via SQLAlchemy only when DATABASE_URL is
    # configured, so the service still runs without a database (and with
    # migrations/001_init.sql applied when it is configured).
    document_id = None
    if os.getenv("DATABASE_URL"):
        with SessionLocal() as session:
            document = save_document(
                session,
                filename=file.filename,
                storage_path=str(filepath),
                page_chunks=page_chunks,
            )
            session.commit()
            document_id = document.id

    return {
        "filename": file.filename,
        "saved_to": str(filepath),
        "pages": pages,
        "chunks": len(page_chunks),
        "preview": text[:500],
        "document_id": document_id,
    }
