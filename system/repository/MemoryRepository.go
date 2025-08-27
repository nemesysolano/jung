package repository

import (
	"encoding/json"
	"fmt"
	"jung/env"
	"jung/model"

	"github.com/go-redis/redis"
)

type MemoryRepository interface {
	SaveMemory(memory *model.Memory) error
	GetMemory(clientId string) (*model.Memory, error)
}

type MemoryRepositoryImpl struct {
	RedisHost string
	Client    *redis.Client
}

func NewMemoryRepository(environment *env.EnvironmentStruct) MemoryRepository {
	client := redis.NewClient(&redis.Options{
		Addr: environment.RedisHost,
	})
	return &MemoryRepositoryImpl{
		RedisHost: environment.RedisHost,
		Client:    client,
	}
}

func (repo *MemoryRepositoryImpl) SaveMemory(memory *model.Memory) error {
	data, err := json.Marshal(memory)
	if err != nil {
		return err
	}

	err = repo.Client.Set(memory.ClientId, data, 0).Err()
	if err != nil {
		return err
	}
	return nil
}

func (repo *MemoryRepositoryImpl) GetMemory(clientId string) (*model.Memory, error) {
	data, err := repo.Client.Get(clientId).Result()

	if err != nil {
		if err == redis.Nil {
			// No record found, return empty memory with clientId set
			return &model.Memory{ClientId: clientId, History: []string{}}, nil
		}
		return nil, fmt.Errorf("error retrieving memory for client ID %s: %v", clientId, err)
	}

	var memory model.Memory
	err = json.Unmarshal([]byte(data), &memory)
	if err != nil {
		return nil, err
	}
	return &memory, nil
}
