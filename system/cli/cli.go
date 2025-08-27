package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"jung/appcontext"
	"jung/model"
	"log"
	"os"
	"path/filepath"
)

type Executor func(args []string) int

var ExecutorsMap = map[string]Executor{
	"load":     Load,
	"search":   Search,
	"generate": GenerateText,
}

func Load(args []string) int {
	appContext := appcontext.ApplicationContext
	documentService := appContext.DocumentService
	var count uint32 = 0

	if len(args) < 2 {
		fmt.Println("Load command pattern is 'load <file>'")
		return -1
	}

	fileInfo, err := os.Stat(args[1])
	if os.IsNotExist(err) {
		fmt.Printf("File %s does not exist\n", args[1])
		return -1
	}

	absPath, _ := filepath.Abs(args[1])
	if fileInfo.IsDir() {
		fmt.Printf("Loading documents from folder: %s\n", absPath)
		count, err = documentService.LoadDocumentsFromFilesInFolder(absPath)
	} else {
		fmt.Printf("Loading documents from file: %s\n", absPath)
		count, err = documentService.LoadDocummentsFromFile(absPath)
	}

	if err != nil {
		if count == 0 {
			log.Fatalf("Failed to load documents: %v", err)
			return -1
		} else {
			log.Printf("Some documents (%d) where loaded from %s\n", count, args[1])
		}
	}
	return 0
}

func Search(args []string) int {
	appContext := appcontext.ApplicationContext
	llmService := appContext.LLMService
	if len(args) < 2 {
		fmt.Println("Search command pattern is 'search <query>'")
		os.Exit(1)
	}

	query := args[1]
	results, err := llmService.SearchDocuments(context.Background(), &model.SearchDocumentRequest{Query: query})
	if err != nil {
		log.Fatalf("Failed to search documents: %v", err)
		return -1
	}

	jsonBytes, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal results: %v", err)
		return -1
	}
	fmt.Println(string(jsonBytes))
	return 0
}

func GenerateText(args []string) int {
	appContext := appcontext.ApplicationContext
	llmService := appContext.LLMService

	if len(args) < 3 {
		fmt.Println("GenerateText command pattern is 'generate <userId> <prompt>'")
		os.Exit(1)
	}

	response, err := llmService.GenerateText(context.Background(), &model.QuestionDTO{
		UserID: args[1],
		Prompt: args[2],
	})

	if err != nil {
		log.Fatalf("Failed to generate text: %v", err)
		return -1
	}

	jsonBytes, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal response: %v", err)
		return -1
	}
	fmt.Println(string(jsonBytes))
	return 0
}
