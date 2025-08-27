package model

type SearchDocumentResponse struct {
	Results []RetrievedDocumentDTO `json:"results"`
}
