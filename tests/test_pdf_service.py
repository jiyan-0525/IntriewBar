import fitz

from docpilot.services.pdf_service import extract_chunks, extract_page_chunks


def _make_pdf(path, page_texts):
    doc = fitz.open()
    for text in page_texts:
        page = doc.new_page()
        page.insert_text((72, 72), text)
    doc.save(path)
    doc.close()


def test_extract_page_chunks_preserves_page_numbers(tmp_path):
    pdf = tmp_path / "sample.pdf"
    _make_pdf(pdf, ["Page one text", "Page two text"])

    pages, full_text, page_chunks = extract_page_chunks(str(pdf))

    assert pages == 2
    assert "Page one text" in full_text
    assert "Page two text" in full_text
    assert {page_number for page_number, _ in page_chunks} == {1, 2}
    assert any("Page one" in content for _, content in page_chunks)
    assert any("Page two" in content for _, content in page_chunks)


def test_extract_chunks_backward_compatible(tmp_path):
    pdf = tmp_path / "sample.pdf"
    _make_pdf(pdf, ["Hello from page one"])

    pages, chunks = extract_chunks(str(pdf))

    assert pages == 1
    assert len(chunks) == 1
    assert "Hello from page one" in chunks[0]
