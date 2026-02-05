package pipefy

import "fmt"

// PipeField representa um campo do Pipe.
type PipeField struct {
	ID       string
	Label    string
	Type     string
	Required bool
}

// Card representa um card do Pipefy.
type Card struct {
	ID    string
	Title string
}

// ListPipeFields retorna os campos do Pipe.
func (c *Client) ListPipeFields() ([]PipeField, error) {
	query := `
		query GetPipeFields($pipeId: ID!) {
			pipe(id: $pipeId) {
				name
				start_form_fields {
					id
					label
					type
					required
				}
			}
		}
	`

	variables := map[string]interface{}{
		"pipeId": c.PipeID,
	}

	resp, err := c.ExecuteGraphQL(query, variables)
	if err != nil {
		return nil, err
	}

	var fields []PipeField

	if pipe, ok := resp["pipe"].(map[string]interface{}); ok {
		if formFields, ok := pipe["start_form_fields"].([]interface{}); ok {
			for _, f := range formFields {
				if field, ok := f.(map[string]interface{}); ok {
					pf := PipeField{
						ID:    getStringField(field, "id"),
						Label: getStringField(field, "label"),
						Type:  getStringField(field, "type"),
					}
					if req, ok := field["required"].(bool); ok {
						pf.Required = req
					}
					fields = append(fields, pf)
				}
			}
		}
	}

	return fields, nil
}

// GetPipeName retorna o nome do Pipe.
func (c *Client) GetPipeName() (string, error) {
	query := `
		query GetPipeName($pipeId: ID!) {
			pipe(id: $pipeId) {
				name
			}
		}
	`

	variables := map[string]interface{}{
		"pipeId": c.PipeID,
	}

	resp, err := c.ExecuteGraphQL(query, variables)
	if err != nil {
		return "", err
	}

	if pipe, ok := resp["pipe"].(map[string]interface{}); ok {
		if name, ok := pipe["name"].(string); ok {
			return name, nil
		}
	}

	return "", fmt.Errorf("não foi possível obter o nome do pipe")
}

// GetCards retorna todos os cards do Pipe (com paginação).
func (c *Client) GetCards() ([]Card, error) {
	var allCardsList []Card
	var cursor string
	hasMore := true

	for hasMore {
		cards, nextCursor, err := c.getCardsPage(cursor)
		if err != nil {
			return nil, err
		}

		allCardsList = append(allCardsList, cards...)

		if nextCursor == "" || len(cards) == 0 {
			hasMore = false
		} else {
			cursor = nextCursor
		}
	}

	return allCardsList, nil
}

// getCardsPage retorna uma página de cards.
func (c *Client) getCardsPage(cursor string) ([]Card, string, error) {
	query := `
		query GetCards($pipeId: ID!, $after: String) {
			allCards(pipeId: $pipeId, first: 100, after: $after) {
				edges {
					node {
						id
						title
					}
				}
				pageInfo {
					endCursor
					hasNextPage
				}
			}
		}
	`

	variables := map[string]interface{}{
		"pipeId": c.PipeID,
	}
	if cursor != "" {
		variables["after"] = cursor
	}

	resp, err := c.ExecuteGraphQL(query, variables)
	if err != nil {
		return nil, "", err
	}

	var cards []Card
	var nextCursor string

	if allCards, ok := resp["allCards"].(map[string]interface{}); ok {
		if edges, ok := allCards["edges"].([]interface{}); ok {
			for _, e := range edges {
				if edge, ok := e.(map[string]interface{}); ok {
					if node, ok := edge["node"].(map[string]interface{}); ok {
						card := Card{
							ID:    getStringField(node, "id"),
							Title: getStringField(node, "title"),
						}
						cards = append(cards, card)
					}
				}
			}
		}

		if pageInfo, ok := allCards["pageInfo"].(map[string]interface{}); ok {
			if hasNext, ok := pageInfo["hasNextPage"].(bool); ok && hasNext {
				nextCursor = getStringField(pageInfo, "endCursor")
			}
		}
	}

	return cards, nextCursor, nil
}

// getStringField obtém um campo string de um map.
func getStringField(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
