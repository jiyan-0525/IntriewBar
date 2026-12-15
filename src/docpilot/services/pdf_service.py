import fitz
from langchain_text_splitters import RecursiveCharacterTextSplitter


def _splitter() -> RecursiveCharacterTextSplitter:
    return RecursiveCharacterTextSplitter(
        chunk_size=1000,
        chunk_overlap=200,
    )


def extract_page_chunks(
    filepath: str,
) -> tuple[int, str, list[tuple[int, str]]]:
    """Extract text from a PDF and chunk it page by page.

    Returns ``(pages, full_text, page_chunks)`` where ``page_chunks`` is a
    list of ``(page_number, chunk_text)`` pairs (1-based page numbers), so
    every chunk keeps the page it came from for citations and storage.
    """
    with fitz.open(filepath) as doc:
        page_texts = [
            (page_number, page.get_text())
            for page_number, page in enumerate(doc, start=1)
        ]
        pages = len(doc)

    splitter = _splitter()
    page_chunks: list[tuple[int, str]] = []
    for page_number, page_text in page_texts:
        for chunk in splitter.split_text(page_text):
            page_chunks.append((page_number, chunk))

    full_text = "\n".join(text for _, text in page_texts)
    return pages, full_text, page_chunks


def extract_chunks(filepath: str) -> tuple[int, list[str]]:
    """Backward-compatible wrapper returning just the chunk texts."""
    pages, _full_text, page_chunks = extract_page_chunks(filepath)
    return pages, [content for _page_number, content in page_chunks]
