// Package pipefy contém a integração com a API GraphQL do Pipefy.
package pipefy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

const (
	// DefaultEndpoint é o endpoint padrão da API Pipefy
	DefaultEndpoint = "https://api.pipefy.com/graphql"
)

// Client é o cliente para a API do Pipefy.
type Client struct {
	Endpoint    string
	Token       string
	PipeID      string
	FieldRazao  string
	FieldCNPJ   string
	FieldPatrim string
	HTTPClient  *http.Client
}

// NewClientFromEnv cria um cliente com as variáveis de ambiente.
func NewClientFromEnv() *Client {
	return &Client{
		Endpoint:    getEnvOrDefault("PIPEFY_ENDPOINT", DefaultEndpoint),
		Token:       os.Getenv("PIPEFY_TOKEN"),
		PipeID:      os.Getenv("PIPEFY_PIPE_ID"),
		FieldRazao:  os.Getenv("PIPEFY_FIELD_RAZAO_SOCIAL"),
		FieldCNPJ:   os.Getenv("PIPEFY_FIELD_CNPJ"),
		FieldPatrim: os.Getenv("PIPEFY_FIELD_PATRIMONIO"),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GraphQLRequest representa uma requisição GraphQL.
type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

// GraphQLResponse representa uma resposta GraphQL genérica.
type GraphQLResponse struct {
	Data   map[string]interface{} `json:"data,omitempty"`
	Errors []GraphQLError         `json:"errors,omitempty"`
}

// GraphQLError representa um erro GraphQL.
type GraphQLError struct {
	Message string `json:"message"`
}

// ExecuteGraphQL executa uma query/mutation GraphQL.
func (c *Client) ExecuteGraphQL(query string, variables map[string]interface{}) (map[string]interface{}, error) {
	body := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar request: %w", err)
	}

	req, err := http.NewRequest("POST", c.Endpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("erro ao criar request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro na requisição: %w", err)
	}
	defer resp.Body.Close()

	var result GraphQLResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	// Verificar erros GraphQL
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("erro GraphQL: %s", result.Errors[0].Message)
	}

	return result.Data, nil
}

// Validate verifica se o cliente está configurado corretamente.
func (c *Client) Validate() error {
	if c.Token == "" {
		return fmt.Errorf("PIPEFY_TOKEN não configurado")
	}
	if c.PipeID == "" {
		return fmt.Errorf("PIPEFY_PIPE_ID não configurado")
	}
	return nil
}

// getEnvOrDefault retorna o valor da variável de ambiente ou o valor padrão.
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
