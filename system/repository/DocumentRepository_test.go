package repository_test

import (
	"jung/appcontext"
	"jung/model"
	"log"
	"math/rand/v2"
	"testing"

	"github.com/pgvector/pgvector-go"
)

func RandomVector(size int) pgvector.Vector {
	v := make([]float32, size)
	for i := range v {
		v[i] = rand.Float32()
	}
	return pgvector.NewVector(v)
}

func TestCreateDocument(t *testing.T) {
	document := model.Document{
		FilePath:        "test/path/to/document.txt",
		Chunk:           "Chunk",
		LemmatizedChunk: "Lemmatized Chunk",
		Embedding:       RandomVector(1024), // Example vector
	}
	repo := appcontext.ApplicationContext.DocumentRepository

	id, err := repo.Create(&document)
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}

	if id < 1 {
		t.Fatal("Expected non-zero document ID")
	}

	log.Println("Document created successfully with ID = ", id)
}
