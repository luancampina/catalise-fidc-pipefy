package pipefy

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/catalise/fidc-pipefy/internal/cvm"
	"github.com/catalise/fidc-pipefy/internal/report"
)

// ListFieldsHelper lista os campos do Pipe com formatação.
func (c *Client) ListFieldsHelper(logger *report.Logger) error {
	pipeName, err := c.GetPipeName()
	if err != nil {
		return fmt.Errorf("erro ao obter nome do pipe: %w", err)
	}

	fields, err := c.ListPipeFields()
	if err != nil {
		return fmt.Errorf("erro ao listar campos: %w", err)
	}

	logger.Info("Campos do Pipe \"%s\":", pipeName)
	fmt.Println()

	table := report.NewTable("Field ID", "Label", "Type", "Required")
	for _, f := range fields {
		required := "false"
		if f.Required {
			required = "true"
		}
		table.AddRow(f.ID, f.Label, f.Type, required)
	}
	table.Print()

	fmt.Println()
	logger.Info("💡 Copie os Field IDs para o arquivo .env")

	return nil
}

// ClearCardsHelper remove todos os cards do Pipe.
func (c *Client) ClearCardsHelper(logger *report.Logger) error {
	cards, err := c.GetCards()
	if err != nil {
		return fmt.Errorf("erro ao listar cards: %w", err)
	}

	if len(cards) == 0 {
		logger.Info("Nenhum card encontrado no Pipe.")
		return nil
	}

	logger.Warn("⚠️  Esta ação irá DELETAR todos os cards do Pipe!")
	logger.Info("Cards encontrados: %d", len(cards))
	fmt.Println()

	// Confirmação
	fmt.Print("Tem certeza? Digite 'CONFIRMAR' para prosseguir: ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input != "CONFIRMAR" {
		logger.Info("Operação cancelada.")
		return nil
	}

	fmt.Println()
	logger.Info("Deletando cards...")

	// Coletar IDs
	var cardIDs []string
	for _, card := range cards {
		cardIDs = append(cardIDs, card.ID)
	}

	// Deletar em paralelo
	errors := c.DeleteCardsParallel(cardIDs, 5)

	deletedCount := len(cards) - len(errors)
	logger.OK("%d cards deletados com sucesso", deletedCount)

	if len(errors) > 0 {
		logger.Error("%d falhas ao deletar", len(errors))
	}

	return nil
}

// TestCardHelper cria um card de teste e o deleta.
func (c *Client) TestCardHelper(logger *report.Logger) error {
	logger.Info("🧪 Testando criação de card...")
	fmt.Println()

	// Criar card de teste
	logger.Info("Criando card de teste...")
	testFundo := cvm.Fundo{
		CNPJ:          "00.000.000/0001-91",
		DenomSocial:   "TESTE - Card de Integração (deletar)",
		PatrimonioLiq: "0",
	}

	cardID, err := c.CreateCard(testFundo)
	if err != nil {
		logger.Error("Falha ao criar card de teste: %v", err)
		return err
	}
	logger.OK("Card criado: ID %s", cardID)

	// Deletar card
	logger.Info("Deletando card de teste...")
	if err := c.DeleteCard(cardID); err != nil {
		logger.Error("Falha ao deletar card de teste: %v", err)
		return err
	}
	logger.OK("Card deletado")

	fmt.Println()
	logger.Info("✅ Teste concluído com sucesso!")
	logger.Info("A integração com Pipefy está funcionando corretamente.")

	return nil
}
