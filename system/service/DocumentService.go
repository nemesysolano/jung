package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"jung/model"
	"jung/repository"
	"log"
	"os"
	"sync"

	"github.com/go-pg/pg/v10"
	"github.com/pgvector/pgvector-go"
)

type DocumentService interface {
	LoadDocumentsFromFilesInFolder(folderPath string) (uint32, error)
	LoadDocummentsFromFile(filePath string) (uint32, error)
}

type DocumentServiceImpl struct {
	documentRepository repository.DocumentRepository
	llmService         LLMService
}

type LemmatizeoadDocummentsFromDirEntryResult struct {
	Error  string
	Loaded uint32
}

func NewDocumentService(documentRepository repository.DocumentRepository, llmService LLMService) DocumentService {
	return &DocumentServiceImpl{
		documentRepository: documentRepository,
		llmService:         llmService,
	}
}

func (service *DocumentServiceImpl) LoadDocummentsFromFileWithConnection(connection *pg.DB, filePath string) (uint32, error) {
	var documents model.DocumentsDTO
	var errorCount uint32 = 0
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return 0, fmt.Errorf("file does not exist: %s", filePath)
	}

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return 0, err
	}
	if fileInfo.IsDir() {
		return 0, errors.New("provided filePath is a directory, not a file")
	}

	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}

	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&documents); err != nil {
		return 0, err
	}

	for index, documentDTO := range documents.Documents {
		embedding, err := service.llmService.EmbedText(context.Background(), documentDTO.LemmatizedChunk)

		if err != nil {
			errorCount++
			log.Printf("[WARN] LoadDocummentsFromFile->Failed to embed text for document: %d, error: %v\n", index, err)
			continue
		}

		document := model.Document{
			FilePath:        fileInfo.Name(),
			Chunk:           documentDTO.Chunk,
			LemmatizedChunk: documentDTO.LemmatizedChunk,
			Embedding:       pgvector.NewVector(embedding),
		}
		_, err = service.documentRepository.Create(&document)
		if err != nil {
			errorCount++
			log.Printf("[WARN] LoadDocummentsFromFile->Failed to create document: %d, error: %v\n", index, err)
			continue
		}
	}

	length := uint32(len(documents.Documents))
	if errorCount > 0 {
		return length - errorCount, fmt.Errorf("[WARN] LoadDocummentsFromFile -> %d documents out of %d could not be loaded", errorCount, length)
	}
	return length, nil
}

func (service *DocumentServiceImpl) LoadDocummentsFromFile(filePath string) (uint32, error) {
	connection, err := service.documentRepository.GetDb().Connect()
	if err != nil {
		return 0, err
	}
	defer connection.Close()

	length, err := service.LoadDocummentsFromFileWithConnection(connection, filePath)
	return length, err
}

func (service *DocumentServiceImpl) loadDocummentsFromDirEntry(folderPath string, waitGroup *sync.WaitGroup, index int, results []LemmatizeoadDocummentsFromDirEntryResult, entries []os.DirEntry) {
	connection, err := service.documentRepository.GetDb().Connect()
	if err != nil {
		results[index] = LemmatizeoadDocummentsFromDirEntryResult{Error: err.Error()}
		return
	}
	defer connection.Close()
	defer waitGroup.Done()

	log.Printf("Loading document from file: %s/%s\n", folderPath, entries[index].Name())
	loaded, err := service.LoadDocummentsFromFileWithConnection(connection, fmt.Sprintf("%s/%s", folderPath, entries[index].Name()))
	if err != nil {
		results[index] = LemmatizeoadDocummentsFromDirEntryResult{Error: fmt.Sprintf("Error loading %s: %v", entries[index].Name(), err), Loaded: loaded}
	} else {
		results[index] = LemmatizeoadDocummentsFromDirEntryResult{Loaded: loaded}
	}

	log.Printf("Finished loading document from file: %s/%s\n", folderPath, entries[index].Name())

}

func (service *DocumentServiceImpl) LoadDocumentsFromFilesInFolder(folderPath string) (uint32, error) {
	var errorCount uint32 = 0
	var loaded uint32 = 0
	files, err := os.ReadDir(folderPath)
	if err != nil {
		return 0, err
	}

	var results = make([]LemmatizeoadDocummentsFromDirEntryResult, len(files))
	waitGroup := &sync.WaitGroup{}
	waitGroup.Add(len(files))

	for index := range files {
		service.loadDocummentsFromDirEntry(folderPath, waitGroup, index, results, files)
	}

	waitGroup.Wait()
	for _, result := range results {
		if result.Error != "" {
			errorCount++
		}
		loaded += result.Loaded
	}

	if errorCount > 0 {
		return loaded, errors.New("[WARN] some files could not be loaded")
	}
	return loaded, nil
}
