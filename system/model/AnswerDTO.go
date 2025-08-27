package model

type AnswerDTO struct {
	Think       string   `json:"think"`
	Text        string   `json:"text"`
	Score       float32  `json:"score"`
	DocumentIds []uint64 `json:"documentIds"`
}
