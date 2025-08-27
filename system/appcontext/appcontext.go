package appcontext

import (
	"jung/env"
	"jung/http"
	"jung/repository"
	"jung/service"
)

type ApplicationContextStruct struct {
	Environment        *env.EnvironmentStruct
	Database           *repository.DatabaseStruct
	DocumentRepository repository.DocumentRepository
	MemoryRepository   repository.MemoryRepository
	LLMService         service.LLMService
	DocumentService    service.DocumentService
	Http               http.Http
}

var ApplicationContext *ApplicationContextStruct

func init() {
	environment := env.NewEnvironment()
	database := repository.NewDatabase(environment)
	documentRepository := repository.NewDocumentRepository(database)
	memoryRepository := repository.NewMemoryRepository(environment)
	llmService := service.NewLLMService(environment, documentRepository, memoryRepository)

	ApplicationContext = &ApplicationContextStruct{
		Environment:        environment,
		Database:           database,
		DocumentRepository: documentRepository,
		MemoryRepository:   memoryRepository,
		LLMService:         llmService,
		DocumentService:    service.NewDocumentService(documentRepository, llmService),
		Http:               http.NewHttp(environment.HttpPort, llmService),
	}
}
