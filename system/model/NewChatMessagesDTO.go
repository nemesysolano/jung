package model

import "github.com/ollama/ollama/api"

type NewChatMessagesDTO struct {
	Messages    []api.Message
	DocumentIds []uint64
}
