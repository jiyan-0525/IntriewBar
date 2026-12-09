from pathlib import Path
import fitz
from fastapi import FastAPI, File, UploadFile
from langchain_text_splitters import RecursiveCharacterTextSplitter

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

    doc = fitz.open(filepath)

    text = ""

    for page in doc:
        text += page.get_text()

    pages = len(doc)

    splitter = RecursiveCharacterTextSplitter(
        chunk_size=1000,
        chunk_overlap=200,
    )

    chunks = splitter.split_text(text)

    doc.close()

    return {
        "filename": file.filename,
        "saved_to": str(filepath),
        "pages": pages,
        "chunks": len(chunks),
        "preview": text[:500],
}