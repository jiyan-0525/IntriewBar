DocPilot/
├── cmd/
│   ├── api/            # Go 网关（上传、状态查询、转发 /v1/ask 给 Python）
│   ├── cli/
│   └── worker/         # Go 入库 Worker（PDF -> 切块 -> Embedding -> pgvector）
├── internal/
│   ├── api/
│   ├── auth/
│   ├── chunking/
│   ├── documents/
│   ├── embedding/
│   ├── ingestion/
│   ├── observability/
│   ├── parsing/
│   └── storage/
├── agent/              # Python FastAPI Agent 服务
│   ├── pyproject.toml
│   └── app/
│       ├── main.py
│       ├── db.py           # psycopg + pgvector 余弦检索
│       ├── router.py       # IntentRouter
│       ├── analyzers/
│       │   ├── subject_42.py
│       │   └── resume.py
│       └── citations.py    # CitationBuilder
├── migrations/
├── web/
├── tests/
└── docker-compose.yml

2. Clear Boundary Between Go and PythonLayerOwnerResponsibilityAPI Gateway & UploadGo (cmd/api)POST /v1/documents, GET /v1/documents/{id}, forwards POST /v1/ask to http://agent:8000/v1/agent/askIngestion PipelineGo (cmd/worker)BRPOP docpilot:jobs -> pdftotext -> chunking -> batch embeddings -> insert into document_chunksAgent OrchestratorPython (agent/)Embeds question -> queries document_chunks (<=>) in Postgres -> runs IntentRouter + specialized analyzer -> returns answer + [p. X, Section] citations


3. Minimal Python Agent Service (agent/app/main.py)
Run it with uvicorn app.main:app --port 8000 (using fastapi, psycopg[binary], pgvector, openai, pydantic):


```bash

import os
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import psycopg
from pgvector.psycopg import register_vector
from openai import OpenAI

app = FastAPI(title="DocPilot Agent")
client = OpenAI(api_key=os.environ["OPENAI_API_KEY"])
DB_URL = os.getenv("DATABASE_URL", "postgresql://docpilot:docpilot_password@localhost:5432/docpilot")


class AskRequest(BaseModel):
    document_id: str = ""
    question: str


class Citation(BaseModel):
    page_number: int
    section: str
    label: str


class AskResponse(BaseModel):
    intent: str
    answer: str
    citations: list[Citation]


def route_intent(question: str) -> str:
    q = question.lower()
    if any(k in q for k in ["mandatory", "forbidden", "evaluation", "turn in", "必做", "禁止", "评分", "必须实现"]):
        return "subject_42"
    if any(k in q for k in ["jd", "resume", "fit", "cv", "简历", "匹配", "岗位"]):
        return "resume"
    return "general_qa"


def retrieve_chunks(query: str, doc_id: str, limit: int = 6) -> list[dict]:
    emb = client.embeddings.create(model="text-embedding-3-small", input=query).data[0].embedding
    with psycopg.connect(DB_URL) as conn:
        register_vector(conn)
        with conn.cursor() as cur:
            cur.execute(
                """
                SELECT page_number, section, content, 1 - (embedding <=> %s::vector) AS similarity
                FROM document_chunks
                WHERE (%s = '' OR document_id = %s)
                ORDER BY embedding <=> %s::vector
                LIMIT %s
                """,
                (emb, doc_id, doc_id, emb, limit),
            )
            return [
                {"page_number": r[0], "section": r[1], "content": r[2], "similarity": float(r[3])}
                for r in cur.fetchall()
            ]


@app.post("/v1/agent/ask", response_model=AskResponse)
def ask(req: AskRequest):
    if not req.question.strip():
        raise HTTPException(status_code=400, detail="question is required")

    intent = route_intent(req.question)
    hits = retrieve_chunks(req.question, req.document_id, limit=6)

    seen = set()
    citations = []
    context_blocks = []
    for h in hits:
        key = (h["page_number"], h["section"])
        if key not in seen:
            seen.add(key)
            citations.append(
                Citation(
                    page_number=h["page_number"],
                    section=h["section"],
                    label=f"[p. {h['page_number']}, {h['section']}]",
                )
            )
        context_blocks.append(f"[p. {h['page_number']} | {h['section']}]\n{h['content']}")

    prompts = {
        "subject_42": "You are a 42 School subject analyzer. Summarize Goal, Mandatory Features, Forbidden Rules, and Evaluation Criteria with [p. X] citations.",
        "resume": "You are a technical recruiter & career coach. Extract skills/experience from the resume context and evaluate JD fit with [p. X] citations.",
        "general_qa": "Answer strictly using the provided PDF context and cite [p. X] for each claim.",
    }

    completion = client.chat.completions.create(
        model="gpt-4o-mini",
        temperature=0.2,
        messages=[
            {"role": "system", "content": prompts[intent]},
            {"role": "user", "content": f"Question:\n{req.question}\n\nContext:\n" + "\n\n".join(context_blocks)},
        ],
    )

    return AskResponse(
        intent=intent,
        answer=completion.choices[0].message.content or "",
        citations=citations,
    )

```
