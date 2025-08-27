package model

import (
	"fmt"
	"regexp"
)

type Memory struct {
	ClientId string
	History  []string
}

var clientIdValidator = regexp.MustCompile(`^\w+\.\w+$`)

func NewMemory(clientId string) (*Memory, error) {

	if !IsValidClientId(clientId) {
		return nil, fmt.Errorf("invalid clientId: %s must be two words separated by '.', max 64 characters", clientId)
	}

	return &Memory{
		ClientId: clientId,
		History:  []string{},
	}, nil
}

func IsValidClientId(clientId string) bool {
	if len(clientId) == 0 || len(clientId) > 64 {
		return false
	}

	return clientIdValidator.MatchString(clientId)
}

func (memory *Memory) AddToHistory(item string) {
	if len(memory.History) > 10 {
		memory.History = memory.History[1:] // Remove the oldest item
	}
	memory.History = append(memory.History, item)
}
