package model

import "github.com/pgvector/pgvector-go"

type RetrievedDocumentDTO struct {
	ID              uint64          `db:"id"`
	FilePath        string          `db:"file_path"`
	Chunk           string          `db:"chunk"`
	LemmatizedChunk string          `db:"lemmatized_chunk"`
	Embedding       pgvector.Vector `db:"embedding"`
	Rank            float64         `db:"rank"`
	VectorDistance  float32         `db:"vector_distance"`
}
