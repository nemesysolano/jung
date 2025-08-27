package service

import (
	"context"
	"jung/model"
)

type LLMService interface {
	EmbedText(ctx context.Context, text string) ([]float32, error)
	GenerateText(ctx context.Context, question *model.QuestionDTO) (*model.AnswerDTO, error)
	SearchDocuments(ctx context.Context, request *model.SearchDocumentRequest) (*model.SearchDocumentResponse, error)
}
