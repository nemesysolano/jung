package model

import (
	"github.com/pgvector/pgvector-go"
)

type Document struct {
	ID              uint64          `gorm:"primaryKey;column:id"`
	FilePath        string          `gorm:"column:file_path;type:varchar(256);not null"`
	Chunk           string          `gorm:"column:chunk;type:text;not null"`
	LemmatizedChunk string          `gorm:"column:lemmatized_chunk;type:text;not null"`
	Embedding       pgvector.Vector `gorm:"column:embedding;type:vector(1024);not null"`
}

func (Document) TableName() string {
	return "documents"
}

func NewDocument(dto DocumentDTO) Document {
	embedding := pgvector.NewVector(dto.Embedding)

	return Document{
		Chunk:           dto.Chunk,
		LemmatizedChunk: dto.LemmatizedChunk,
		Embedding:       embedding,
	}
}
