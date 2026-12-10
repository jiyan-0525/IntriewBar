import fitz

from langchain_text_splitters import RecursiveCharacterTextSplitter


def extract_chunks(filepath: str):
    with fitz.open(filepath) as doc:
        text = ""

        for page in doc:
            text += page.get_text()

        pages = len(doc)

    splitter = RecursiveCharacterTextSplitter(
        chunk_size=1000,
        chunk_overlap=200,
    )

    chunks = splitter.split_text(text)

    return pages, chunks