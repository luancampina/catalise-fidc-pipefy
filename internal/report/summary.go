package report

import (
	"fmt"
	"time"
)

// ExecutionSummary representa o resumo de uma execução.
type ExecutionSummary struct {
	RunID        string
	StartTime    time.Time
	EndTime      time.Time
	TotalFundos  int
	CardsCreated int
	CardsFailed  int
	Workers      int
}

// Print imprime o relatório de execução.
func (s *ExecutionSummary) Print(logger *Logger) {
	duration := s.EndTime.Sub(s.StartTime)
	successRate := float64(s.CardsCreated) / float64(s.TotalFundos) * 100

	logger.Header("RELATÓRIO DA EXECUÇÃO")

	fmt.Printf("%s Run ID: %s%s%s\n", PrefixInfo, Cyan, s.RunID, Reset)
	fmt.Printf("%s Duração: %s%.2fs%s\n", PrefixInfo, Cyan, duration.Seconds(), Reset)
	fmt.Printf("%s Workers utilizados: %s%d%s\n", PrefixInfo, Cyan, s.Workers, Reset)

	logger.Separator()

	fmt.Printf("%s Fundos processados: %s%d%s\n", PrefixInfo, BoldWhite, s.TotalFundos, Reset)
	fmt.Printf("%s Cards criados: %s%d%s\n", PrefixOK, BoldGreen, s.CardsCreated, Reset)

	if s.CardsFailed > 0 {
		fmt.Printf("%s Falhas: %s%d%s\n", PrefixError, BoldRed, s.CardsFailed, Reset)
	}

	// Success rate with color based on value
	rateColor := BoldGreen
	if successRate < 90 {
		rateColor = BoldYellow
	}
	if successRate < 70 {
		rateColor = BoldRed
	}
	fmt.Printf("%s Taxa de sucesso: %s%.1f%%%s\n", PrefixInfo, rateColor, successRate, Reset)

	// Comparison with sequential
	if s.TotalFundos > 0 {
		seqEstimate := float64(s.TotalFundos) * 0.5 // ~500ms per card
		if duration.Seconds() > 0 {
			speedup := seqEstimate / duration.Seconds()
			fmt.Printf("%s Speedup vs sequencial: %s%.1fx%s mais rápido\n",
				PrefixInfo, BoldCyan, speedup, Reset)
		}
	}

	logger.Header("")
}
