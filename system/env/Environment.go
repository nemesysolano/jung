package env

import (
	"jung/utils"
	"os"
)

type EnvironmentStruct struct {
	OllamaHost            string  `env:"OLLAMA_HOST"`
	OllamaEmbeddingsModel string  `env:"OLLAMA_EMBEDDINGS_MODEL"`
	OllamaChatModel       string  `env:"OLLAMA_CHAT_MODEL"`
	OllamaEmbeddingsLog   bool    `env:"OLLAMA_EMBEDDINGS_LOG"`
	PostgresHost          string  `env:"POSTGRES_HOST"`
	PostgresUser          string  `env:"POSTGRES_USER"`
	PostgresPassword      string  `env:"POSTGRES_PASSWORD"`
	PostgresDatabase      string  `env:"POSTGRES_DATABASE"`
	PostgresSSLMode       string  `env:"POSTGRES_SSLMODE"`
	RedisHost             string  `env:"REDIS_HOST"`
	LemmatizedDir         string  `env:"LEMMATIZED_DIR"`
	OllamaTemperature     float32 `env:"OLLAMA_TEMPERATURE"`
	OllamaRepeatLastN     int     `env:"OLLAMA_REPEAT_LAST_N"`
	OllamaRepeatPenalty   float32 `env:"OLLAMA_REPEAT_PENALTY"`
	OllamaTopK            int     `env:"OLLAMA_TOP_K"`
	OllamaTopP            float32 `env:"OLLAMA_TOP_P"`
	HttpPort              int     `env:"HTTP_PORT"`
}

func NewEnvironment() *EnvironmentStruct {
	environment := &EnvironmentStruct{}
	// Load environment variables into the Config struct
	environment.OllamaChatModel = os.Getenv("OLLAMA_CHAT_MODEL")
	environment.OllamaEmbeddingsModel = os.Getenv("OLLAMA_EMBEDDINGS_MODEL")
	environment.OllamaHost = os.Getenv("OLLAMA_HOST")
	environment.PostgresHost = os.Getenv("POSTGRES_HOST")
	environment.PostgresUser = os.Getenv("POSTGRES_USER")
	environment.PostgresPassword = os.Getenv("POSTGRES_PASSWORD")
	environment.PostgresDatabase = os.Getenv("POSTGRES_DATABASE")
	environment.PostgresSSLMode = os.Getenv("POSTGRES_SSLMODE")
	environment.OllamaEmbeddingsLog = os.Getenv("OLLAMA_EMBEDDINGS_LOG") == "true"
	environment.RedisHost = os.Getenv("REDIS_HOST")
	environment.LemmatizedDir = os.Getenv("LEMMATIZED_DIR")
	environment.OllamaTemperature = utils.String.ExpectsFloat(os.Getenv("OLLAMA_TEMPERATURE"), -1.0)
	environment.OllamaRepeatLastN = utils.String.ExpectsInt(os.Getenv("OLLAMA_REPEAT_LAST_N"), -1)
	environment.OllamaRepeatPenalty = utils.String.ExpectsFloat(os.Getenv("OLLAMA_REPEAT_PENALTY"), -1.0)
	environment.OllamaTopK = utils.String.ExpectsInt(os.Getenv("OLLAMA_TOP_K"), -1)
	environment.OllamaTopP = utils.String.ExpectsFloat(os.Getenv("OLLAMA_TOP_P"), -1.0)
	environment.HttpPort = utils.String.ExpectsInt(os.Getenv("HTTP_PORT"), -1)

	if environment.PostgresHost == "" || environment.PostgresUser == "" || environment.PostgresPassword == "" || environment.PostgresDatabase == "" {
		panic("One or more Postgres environment variables are not set")
	}

	if environment.RedisHost == "" {
		panic("One or more Redis environment variables are not set")
	}

	if environment.OllamaHost == "" || environment.OllamaEmbeddingsModel == "" || environment.OllamaChatModel == "" {
		panic("One or more Ollama environment variables are not set")
	}

	if environment.OllamaTemperature == -1.0 || environment.OllamaRepeatLastN == -1 || environment.OllamaRepeatPenalty == -1.0 || environment.OllamaTopK == -1 || environment.OllamaTopP == -1.0 {
		panic("One or more Ollama environment variables for text generation are not set")
	}

	if environment.HttpPort < 1 {
		panic("HTTP_PORT environment variable is not set")
	}

	return environment
}
