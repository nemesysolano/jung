package service_test

import (
	"fmt"
	"jung/appcontext"
	"testing"
)

func TestLoadDocumentsFromDir(t *testing.T) {
	documentRepository := appcontext.ApplicationContext.DocumentRepository
	documentService := appcontext.ApplicationContext.DocumentService
	environment := appcontext.ApplicationContext.Environment
	lemmatizedDir := environment.LemmatizedDir
	err := documentRepository.DeleteAllDocuments()
	if err != nil {
		t.Fatalf("TestLoadDocumentsFromDir-> failed to delete documents: %v", err)
	}

	filesCount, err := documentService.LoadDocumentsFromFilesInFolder(lemmatizedDir)
	if filesCount == 0 {
		t.Fatalf("TestLoadDocumentsFromDir-> failed to load documents from directory: %v", err)
	}

	fmt.Printf("TestLoadDocumentsFromDir-> %d files loaded successfully\n", filesCount)
}
