package service

import (
	"context"
	"fmt"
	"jung/env"
	"jung/model"
	"jung/repository"
	"jung/utils"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/ollama/ollama/api"
)

type OllamaService struct {
	Environment        *env.EnvironmentStruct
	ollamaClient       *api.Client
	documentRepository repository.DocumentRepository
	memoryRepository   repository.MemoryRepository
}

var (
	FALSE = false
	TRUE  = true
)

func NewLLMService(environment *env.EnvironmentStruct, documentRepository repository.DocumentRepository, memoryRepository repository.MemoryRepository) LLMService {
	url, err := url.Parse(environment.OllamaHost)
	if err != nil {
		panic("Invalid Ollama host URL: " + err.Error())
	}

	client := api.NewClient(url, http.DefaultClient)

	return &OllamaService{
		Environment:        environment,
		ollamaClient:       client,
		documentRepository: documentRepository,
		memoryRepository:   memoryRepository,
	}
}

func (service *OllamaService) GenerateText(ctx context.Context, question *model.QuestionDTO) (*model.AnswerDTO, error) {
	dto, err := service.NewChatMessages(question)
	if err != nil {
		return nil, err
	}

	chatRequest := service.NewChatRequest(dto.Messages)
	response, err := service.Send(chatRequest)
	if err != nil {
		return nil, err
	}

	memory, err := service.memoryRepository.GetMemory(question.UserID)
	if err != nil {
		return nil, err
	}

	memory.AddToHistory(response)
	err = service.memoryRepository.SaveMemory(memory)
	if err != nil {
		log.Printf("[WARN] failed to save memory: %v\n", err)
	}

	think := utils.String.TextBetweenDelimiters(response, "<think>", "</think>")
	text := utils.String.TextAfterDelimiter(response, "</think>")
	return &model.AnswerDTO{
		Think:       think,
		Text:        text,
		Score:       1.0, // Score can be calculated based on some criteria if
		DocumentIds: dto.DocumentIds,
	}, nil
}

func (service *OllamaService) NewChatRequest(messages []api.Message) *api.ChatRequest {
	chatRequest := &api.ChatRequest{
		Model:    service.Environment.OllamaChatModel,
		Messages: messages,
		Options: map[string]interface{}{
			"temperature":    service.Environment.OllamaTemperature,
			"repeat_last_n":  service.Environment.OllamaRepeatLastN,
			"repeat_penalty": service.Environment.OllamaRepeatPenalty,
			"top_k":          service.Environment.OllamaTopK,
			"top_p":          service.Environment.OllamaTopP,
		},
		Stream: &FALSE,
	}

	return chatRequest
}

func (service *OllamaService) Send(request *api.ChatRequest) (string, error) {
	client := service.ollamaClient
	responseMessage := strings.Builder{}

	err := client.Chat(context.Background(), request, func(response api.ChatResponse) error {
		if response.Message.Content != "" {
			responseMessage.WriteString(response.Message.Content)
		}
		return nil
	})

	if err != nil {
		log.Printf("failed to send chat request: %v\n", err)
	}

	return responseMessage.String(), err
}

func (service *OllamaService) EmbedText(ctx context.Context, text string) ([]float32, error) {
	var embeddingRequest api.EmbeddingRequest
	embeddingRequest.Prompt = text
	embeddingRequest.Model = service.Environment.OllamaEmbeddingsModel
	result, err := service.ollamaClient.Embeddings(ctx, &embeddingRequest)
	if err != nil {
		return nil, err
	}

	return float64ToFloat32(result.Embedding), nil
}

func float64ToFloat32(input []float64) []float32 {
	output := make([]float32, len(input))
	for i, v := range input {
		output[i] = float32(v)
	}
	return output
}

func (service *OllamaService) NewChatMessages(question *model.QuestionDTO) (*model.NewChatMessagesDTO, error) {
	messages := []api.Message{
		{Role: "system", Content: "Please answer only questions that are relevant to the provided context and written in English. If a question does not meet these criteria, kindly let the user know."},
		{Role: "system", Content: "When generating use information from context only; Do not use previous information."},
	}
	var searchResponse *model.SearchDocumentResponse
	var err error

	log.Println("Searching documents for question.")
	searchResponse, err = service.SearchDocuments(context.Background(), &model.SearchDocumentRequest{Query: question.Prompt})
	if err != nil {
		return nil, err
	}

	for _, doc := range searchResponse.Results {
		messages = append(messages, api.Message{
			Role:    "system",
			Content: doc.Chunk,
		})
	}

	memory, err := service.memoryRepository.GetMemory(question.UserID)
	if err != nil {
		return nil, err
	}

	for _, history := range memory.History {
		messages = append(messages, api.Message{
			Role:    "assistant",
			Content: history,
		})
	}

	messages = append(messages, api.Message{
		Role:    "user",
		Content: question.Prompt,
	})

	var documentIds []uint64
	for _, doc := range searchResponse.Results {
		documentIds = append(documentIds, doc.ID)
	}

	if len(searchResponse.Results) == 0 {
		return nil, fmt.Errorf("no relevant documents found")
	}

	return &model.NewChatMessagesDTO{
		Messages:    messages,
		DocumentIds: documentIds,
	}, nil
}

func (service *OllamaService) SearchDocuments(ctx context.Context, request *model.SearchDocumentRequest) (*model.SearchDocumentResponse, error) {
	lemmatizedQuery, err := Lemmatize(request.Query)
	if err != nil {
		return nil, err
	}

	lemmatizedQueryVector, err := service.EmbedText(ctx, lemmatizedQuery)
	if err != nil {
		return nil, err
	}

	lemmatizedQuery = strings.Join(strings.Fields(lemmatizedQuery), "|")
	result, err := service.documentRepository.Search(lemmatizedQueryVector, lemmatizedQuery)
	if err != nil {
		return nil, err
	}

	return &model.SearchDocumentResponse{Results: result}, nil
}

func (svc *OllamaService) GetMemory(clientId string) *model.Memory {
	memory, _ := svc.memoryRepository.GetMemory(clientId)
	if memory == nil {
		return &model.Memory{
			ClientId: clientId,
			History:  []string{},
		}
	}
	return memory
}
