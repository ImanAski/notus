package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/pgvector/pgvector-go"
	"net/http"
)

type EmbeddingService interface {
	Generate(text string) (pgvector.Vector, error)
}

type nomicService struct {
	url    string
	model  string
	client *http.Client
}

type embeddingRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type embeddingResponse struct {
	Embeddings pgvector.Vector `json:"embedding"`
}

func (nh *nomicService) Generate(text string) (pgvector.Vector, error) {
	reqBody := embeddingRequest{
		Model:  nh.model,
		Prompt: text,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return pgvector.Vector{}, err
	}

	resp, err := nh.client.Post(nh.url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return pgvector.Vector{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return pgvector.Vector{}, fmt.Errorf(resp.Status)
	}

	var result embeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return pgvector.Vector{}, fmt.Errorf(resp.Status)
	}

	return result.Embeddings, nil
}

func NewNomicService(url, model string) EmbeddingService {
	return &nomicService{
		url:    url,
		model:  "nomic-embed-text",
		client: &http.Client{},
	}
}
