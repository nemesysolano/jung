package service_test

import (
	"context"
	"jung/appcontext"
	"jung/model"
	"strings"
	"testing"
)

func TestSearchDocuments(t *testing.T) {
	questions := []string{
		"On this Juno was frightened",
		"Ulysses knew the voice as that of the goddess",
		"Ascalaphus and Ialmenus, sons of Mars",
		"Ajax brought twelve ships from Salamis",
	}
	llmService := appcontext.ApplicationContext.LLMService

	for _, question := range questions {
		t.Logf("Searching for question: %s", question)
		request := model.SearchDocumentRequest{Query: question}
		response, err := llmService.SearchDocuments(context.Background(), &request)
		if err != nil {
			t.Fatalf("Failed to search documents: %v", err)
		}

		if len(response.Results) == 0 {
			t.Fatalf("Expected non-empty search results for question: %s", question)
		}

		found := false
		for _, doc := range response.Results {
			if doc.Chunk != "" && strings.Contains(strings.ToLower(doc.Chunk), strings.ToLower(question)) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Question '%s' not found in any of the retrieved documents", question)
		}

		t.Logf("Search results for question '%s': %d documents found.\n", question, len(response.Results))
	}
}

func TestGenerateText(t *testing.T) {
	questions := []string{
		"Was Juno ever frightened ?",
		"Did Ulysses ever hear the voice of the goddess?",
		"Were Ascalaphus and Ialmenus sons of Mars?",
		"Did Ajax bring ships from Salamis? If yes, how many?",
	}
	llmService := appcontext.ApplicationContext.LLMService

	for _, question := range questions {
		t.Logf("Answer for question: %s", question)
		request := model.QuestionDTO{Prompt: question, UserID: "rafael.solano"}
		answer, err := llmService.GenerateText(context.Background(), &request)
		if err != nil {
			t.Fatalf("Failed to generate text: %v", err)
		}

		if answer == nil {
			t.Fatalf("Expected non-empty result for question: %s", question)
		}

		t.Logf("Generated answer for question '%s': %s\n", question, answer.Text)
	}
}
