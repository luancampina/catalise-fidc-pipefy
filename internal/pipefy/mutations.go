package pipefy

import (
	"fmt"

	"github.com/catalise/fidc-pipefy/internal/cvm"
)

// CreateCard cria um card no Pipefy para um fundo.
func (c *Client) CreateCard(fundo cvm.Fundo) (string, error) {
	mutation := `
		mutation CreateCard($pipeId: ID!, $fields: [FieldValueInput!]) {
			createCard(input: {
				pipe_id: $pipeId
				fields_attributes: $fields
			}) {
				card {
					id
					title
				}
			}
		}
	`

	variables := map[string]interface{}{
		"pipeId": c.PipeID,
		"fields": []map[string]string{
			{"field_id": c.FieldRazao, "field_value": fundo.DenomSocial},
			{"field_id": c.FieldCNPJ, "field_value": fundo.CNPJ},
			{"field_id": c.FieldPatrim, "field_value": fundo.PatrimonioLiq},
		},
	}

	resp, err := c.ExecuteGraphQL(mutation, variables)
	if err != nil {
		return "", err
	}

	// Extrair card ID da resposta
	if createCard, ok := resp["createCard"].(map[string]interface{}); ok {
		if card, ok := createCard["card"].(map[string]interface{}); ok {
			if id, ok := card["id"].(string); ok {
				return id, nil
			}
		}
	}

	return "", fmt.Errorf("resposta inesperada da API")
}

// DeleteCard deleta um card pelo ID.
func (c *Client) DeleteCard(cardID string) error {
	mutation := `
		mutation DeleteCard($cardId: ID!) {
			deleteCard(input: { id: $cardId }) {
				success
			}
		}
	`

	variables := map[string]interface{}{
		"cardId": cardID,
	}

	resp, err := c.ExecuteGraphQL(mutation, variables)
	if err != nil {
		return err
	}

	// Verificar sucesso
	if deleteCard, ok := resp["deleteCard"].(map[string]interface{}); ok {
		if success, ok := deleteCard["success"].(bool); ok && success {
			return nil
		}
	}

	return fmt.Errorf("falha ao deletar card %s", cardID)
}
