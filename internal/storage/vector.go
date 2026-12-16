package storage

import (
	"context"
	"fmt"

	"github.com/pgvector/pgvector-go"
)

// DocumentChunk represents a text chunk and its similarity score from pgvector.
type DocumentChunk struct {
	ID         int64
	DocumentID string
	ChunkIndex int
	PageNumber int
	Section    string
	Content    string
	Score      float64
}

// SaveDocument inserts a document record so chunks can reference it.
func (s *PostgresStore) SaveDocument(ctx context.Context, id, filename, docType, storagePath string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO documents (id, filename, doc_type, storage_path, status)
		 VALUES ($1, $2, $3, $4, 'ready')`,
		id, filename, docType, storagePath,
	)
	if err != nil {
		return fmt.Errorf("save document: %w", err)
	}
	return nil
}

// SaveChunk stores a text chunk along with its 1536-dim embedding vector.
func (s *PostgresStore) SaveChunk(ctx context.Context, docID string, chunkIndex, pageNumber int, section, content string, embedding []float32) error {
	vec := pgvector.NewVector(embedding)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO document_chunks (document_id, chunk_index, page_number, section, content, embedding)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		docID, chunkIndex, pageNumber, section, content, vec,
	)
	if err != nil {
		return fmt.Errorf("save chunk: %w", err)
	}
	return nil
}

// SearchChunks finds the top-k most similar chunks using cosine distance (<=>).
func (s *PostgresStore) SearchChunks(ctx context.Context, queryEmbedding []float32, limit int) ([]DocumentChunk, error) {
	vec := pgvector.NewVector(queryEmbedding)
	rows, err := s.pool.Query(ctx,
		`SELECT id, document_id, chunk_index, page_number, section, content, 1 - (embedding <=> $1) AS score
		 FROM document_chunks
		 ORDER BY embedding <=> $1
		 LIMIT $2`,
		vec, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("search chunks: %w", err)
	}
	defer rows.Close()

	var results []DocumentChunk
	for rows.Next() {
		var c DocumentChunk
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.ChunkIndex, &c.PageNumber, &c.Section, &c.Content, &c.Score); err != nil {
			return nil, fmt.Errorf("scan chunk: %w", err)
		}
		results = append(results, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chunks: %w", err)
	}
	return results, nil
}
