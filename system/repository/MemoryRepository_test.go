package repository_test

import (
	"jung/appcontext"
	"jung/model"
	"testing"
)

func TestSaveMemory(t *testing.T) {
	clientId := "rafael.solano"
	memoryRepository := appcontext.ApplicationContext.MemoryRepository
	history := []string{"Command1", "Command2", "Command3"}

	memory, err := model.NewMemory(clientId)
	if err != nil {
		t.Fatalf("Failed to create new RedisMemory: %v", err)
	}
	memory.History = history

	err = memoryRepository.SaveMemory(memory)
	if err != nil {
		t.Fatalf("Failed to save memory: %v", err)
	}

	retrievedMemory, err := memoryRepository.GetMemory(clientId)
	if err != nil {
		t.Fatalf("Failed to retrieve memory: %v", err)
	}

	if retrievedMemory.ClientId != clientId {
		t.Fatalf("Expected clientId %s, got %s", clientId, retrievedMemory.ClientId)
	}

	if len(retrievedMemory.History) != len(history) {
		t.Fatalf("Expected history length %d, got %d", len(history), len(retrievedMemory.History))
	}

	for i, cmd := range history {
		if retrievedMemory.History[i] != cmd {
			t.Fatalf("Expected history command %s, got %s", cmd, retrievedMemory.History[i])
		}
	}
}
