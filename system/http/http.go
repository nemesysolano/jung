package http

import (
	"context"
	"encoding/json"
	"jung/model"
	"jung/service"
	"net/http"
)

type Http interface {
	Search(search http.ResponseWriter, request *http.Request)
	GenerateText(generate http.ResponseWriter, request *http.Request)
}

type HttpImpl struct {
	Port    int
	Service service.LLMService
}

func NewHttp(port int, service service.LLMService) Http {
	return &HttpImpl{
		Port:    port,
		Service: service,
	}
}

func (impl *HttpImpl) Search(search http.ResponseWriter, request *http.Request) {
	var req model.SearchDocumentRequest
	decoder := json.NewDecoder(request.Body)
	defer request.Body.Close()
	search.Header().Set("Content-Type", "application/json")

	if err := decoder.Decode(&req); err != nil {
		http.Error(search, "the request body does not comply with SearchDocumentRequest definition.", http.StatusUnsupportedMediaType)
		return
	}

	results, err := impl.Service.SearchDocuments(context.Background(), &req)
	if err != nil {
		http.Error(search, "Failed to search documents.", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(search).Encode(results); err != nil {
		http.Error(search, "Failed to encode search results.", http.StatusInternalServerError)
		return
	}
}

func (impl *HttpImpl) GenerateText(generate http.ResponseWriter, request *http.Request) {
	var req model.QuestionDTO
	decoder := json.NewDecoder(request.Body)
	defer request.Body.Close()
	generate.Header().Set("Content-Type", "application/json")

	if err := decoder.Decode(&req); err != nil {
		http.Error(generate, "the request body does not comply with GenerateTextRequest definition.", http.StatusUnsupportedMediaType)
		return
	}

	result, err := impl.Service.GenerateText(context.Background(), &req)
	if err != nil {
		http.Error(generate, "Failed to generate text.", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(generate).Encode(result); err != nil {
		http.Error(generate, "Failed to encode generated text.", http.StatusInternalServerError)
		return
	}
}
