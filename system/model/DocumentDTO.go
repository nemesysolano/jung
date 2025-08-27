package model

type DocumentDTO struct {
	Chunk           string    `json:"plain"`
	LemmatizedChunk string    `json:"lemmatized"`
	Embedding       []float32 `json:"embedding,omitempty"`
}

type DocumentsDTO struct {
	Documents []DocumentDTO `json:"chunks"`
}
