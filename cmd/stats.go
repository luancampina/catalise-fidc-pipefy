package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"github.com/catalise/fidc-pipefy/internal/pipefy"
	"github.com/catalise/fidc-pipefy/internal/report"
	"github.com/catalise/fidc-pipefy/internal/storage"
)

// RunStats exibe estatísticas gerais dos fundos.
func RunStats(logger *report.Logger) {
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err != nil {
		logger.Error("Falha ao abrir banco: %v", err)
		return
	}
	defer db.Close()

	// Stats gerais
	stats, err := db.GetOverallStats()
	if err != nil {
		logger.Error("Falha ao obter stats: %v", err)
		return
	}

	if stats.TotalFundos == 0 {
		logger.Warn("Nenhum dado encontrado no banco. Execute uma ingestão primeiro.")
		return
	}

	logger.Header("ESTATÍSTICAS DOS FUNDOS CATÁLISE")
	logger.Info("Período: %s a %s", stats.PrimeiroSnapshot, stats.UltimoSnapshot)

	fmt.Printf("\n")
	fmt.Printf("  Total de fundos monitorados: %d\n", stats.TotalFundos)
	fmt.Printf("  Patrimônio total atual: %s\n", formatMoney(stats.PatrimonioTotal))
	fmt.Printf("  Snapshots coletados: %d\n", stats.TotalSnapshots)
	fmt.Printf("\n")

	// Top 5 maiores
	logger.Info("TOP 5 MAIORES PATRIMÔNIOS")
	top5, _ := db.GetRankingLiquidez(5, false)

	if len(top5) > 0 {
		table := report.NewTable("#", "Fundo", "Patrimônio Líquido")
		for i, f := range top5 {
			table.AddRow(
				fmt.Sprintf("%d", i+1),
				Truncate(f.RazaoSocial, 30),
				formatMoney(f.PatrimonioLiquido),
			)
		}
		table.Print()
	}

	// Variações
	fmt.Printf("\n")
	logger.Info("MAIORES VARIAÇÕES (30 dias)")
	variacoes, _ := db.GetVariacaoPeriodo(30)

	if len(variacoes) > 0 {
		table2 := report.NewTable("#", "Fundo", "Variação", "Min → Max")
		limit := min(5, len(variacoes))
		for i := 0; i < limit; i++ {
			v := variacoes[i]
			table2.AddRow(
				fmt.Sprintf("%d", i+1),
				Truncate(v.RazaoSocial, 25),
				fmt.Sprintf("%+.1f%%", v.VariacaoPct),
				fmt.Sprintf("%.1fM → %.1fM", v.PLMinimo/1e6, v.PLMaximo/1e6),
			)
		}
		table2.Print()
	}
}

// RunStatsExtremes exibe os meses de maior/menor liquidez por fundo.
func RunStatsExtremes(logger *report.Logger) {
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err != nil {
		logger.Error("Falha ao abrir banco: %v", err)
		return
	}
	defer db.Close()

	logger.Header("MESES DE MAIOR E MENOR LIQUIDEZ POR FUNDO")

	extremes, err := db.GetMesesExtremos()
	if err != nil {
		logger.Error("Falha ao obter dados: %v", err)
		return
	}

	if len(extremes) == 0 {
		logger.Warn("Dados insuficientes. São necessários múltiplos meses de snapshots.")
		return
	}

	table := report.NewTable("Fundo", "Mês Maior Liquidez", "Mês Menor Liquidez", "Amplitude")
	for _, e := range extremes {
		table.AddRow(
			Truncate(e.RazaoSocial, 28),
			fmt.Sprintf("%s (R$ %.1fM)", e.MesMaiorLiquidez, e.PLMaior/1e6),
			fmt.Sprintf("%s (R$ %.1fM)", e.MesMenorLiquidez, e.PLMenor/1e6),
			fmt.Sprintf("%+.1f%%", e.Amplitude),
		)
	}
	table.Print()

	// Insights
	fmt.Printf("\n")
	logger.Info("💡 Insights:")

	if len(extremes) > 0 {
		maior := extremes[0]
		fmt.Printf("  • %s teve a maior amplitude (%.1f%%)\n",
			Truncate(maior.RazaoSocial, 30), maior.Amplitude)
	}
}

// RunStatsRanking exibe o ranking de liquidez.
func RunStatsRanking(logger *report.Logger) {
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err != nil {
		logger.Error("Falha ao abrir banco: %v", err)
		return
	}
	defer db.Close()

	logger.Header("RANKING DE LIQUIDEZ")

	// Top 10 maiores
	logger.Info("TOP 10 MAIORES PATRIMÔNIOS")
	top10, _ := db.GetRankingLiquidez(10, false)

	if len(top10) == 0 {
		logger.Warn("Nenhum dado encontrado.")
		return
	}

	table := report.NewTable("#", "Fundo", "CNPJ", "Patrimônio")
	for i, f := range top10 {
		table.AddRow(
			fmt.Sprintf("%d", i+1),
			Truncate(f.RazaoSocial, 30),
			f.CNPJ,
			formatMoney(f.PatrimonioLiquido),
		)
	}
	table.Print()

	// Top 5 menores
	fmt.Printf("\n")
	logger.Info("TOP 5 MENORES PATRIMÔNIOS")
	bottom5, _ := db.GetRankingLiquidez(5, true)

	if len(bottom5) > 0 {
		table2 := report.NewTable("#", "Fundo", "CNPJ", "Patrimônio")
		for i, f := range bottom5 {
			table2.AddRow(
				fmt.Sprintf("%d", i+1),
				Truncate(f.RazaoSocial, 30),
				f.CNPJ,
				formatMoney(f.PatrimonioLiquido),
			)
		}
		table2.Print()
	}
}

// RunStatsFund exibe o histórico de um fundo específico.
func RunStatsFund(cnpj string, logger *report.Logger) {
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err != nil {
		logger.Error("Falha ao abrir banco: %v", err)
		return
	}
	defer db.Close()

	historico, err := db.GetHistoricoFundo(cnpj)
	if err != nil || len(historico) == 0 {
		logger.Error("Fundo não encontrado: %s", cnpj)
		return
	}

	logger.Header(fmt.Sprintf("HISTÓRICO: %s", cnpj))

	table := report.NewTable("Mês", "PL Mínimo", "PL Máximo", "PL Médio", "Var. Mês")

	var plAnterior float64
	for _, h := range historico {
		varStr := "-"
		if plAnterior > 0 {
			varPct := (h.PLMedio - plAnterior) / plAnterior * 100
			varStr = fmt.Sprintf("%+.1f%%", varPct)
		}

		table.AddRow(
			h.Mes,
			formatMoney(h.PLMinimo),
			formatMoney(h.PLMaximo),
			formatMoney(h.PLMedio),
			varStr,
		)

		plAnterior = h.PLMedio
	}
	table.Print()

	// Resumo
	if len(historico) >= 2 {
		primeiro := historico[0]
		ultimo := historico[len(historico)-1]
		crescimento := (ultimo.PLMedio - primeiro.PLMedio) / primeiro.PLMedio * 100

		fmt.Printf("\n")
		logger.Info("RESUMO DO PERÍODO")
		fmt.Printf("  Período analisado: %d meses\n", len(historico))
		fmt.Printf("  Crescimento total: %+.1f%%\n", crescimento)
	}
}

// RunStatsTrend exibe a tendência mensal do patrimônio total.
func RunStatsTrend(logger *report.Logger) {
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err != nil {
		logger.Error("Falha ao abrir banco: %v", err)
		return
	}
	defer db.Close()

	logger.Header("TENDÊNCIA MENSAL DO PATRIMÔNIO TOTAL")

	trend, err := db.GetTendenciaMensal()
	if err != nil {
		logger.Error("Falha ao obter dados: %v", err)
		return
	}

	if len(trend) == 0 {
		logger.Warn("Nenhum dado encontrado.")
		return
	}

	table := report.NewTable("Mês", "Patrimônio Total", "Variação")
	for _, t := range trend {
		varStr := "-"
		if t.VariacaoPct != nil {
			varStr = fmt.Sprintf("%+.1f%%", *t.VariacaoPct)
		}

		table.AddRow(
			t.Mes,
			formatMoney(t.PLTotal),
			varStr,
		)
	}
	table.Print()

	// Resumo
	if len(trend) >= 2 {
		primeiro := trend[0]
		ultimo := trend[len(trend)-1]
		crescimentoTotal := (ultimo.PLTotal - primeiro.PLTotal) / primeiro.PLTotal * 100

		fmt.Printf("\n")
		logger.Info("RESUMO")
		fmt.Printf("  Período: %s a %s (%d meses)\n", primeiro.Mes, ultimo.Mes, len(trend))
		fmt.Printf("  Crescimento total: %+.1f%%\n", crescimentoTotal)
	}
}

// formatMoney formata um valor monetário.
func formatMoney(value float64) string {
	if value >= 1e9 {
		return fmt.Sprintf("R$ %.2fB", value/1e9)
	}
	if value >= 1e6 {
		return fmt.Sprintf("R$ %.2fM", value/1e6)
	}
	if value >= 1e3 {
		return fmt.Sprintf("R$ %.2fK", value/1e3)
	}
	return fmt.Sprintf("R$ %.2f", value)
}

// Truncate trunca uma string para o tamanho máximo.
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// min retorna o menor de dois inteiros.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// RunLastLog exibe os detalhes da última execução.
func RunLastLog(logger *report.Logger) {
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err != nil {
		logger.Error("Falha ao abrir banco: %v", err)
		return
	}
	defer db.Close()

	runID, err := db.GetLastRunID()
	if err != nil {
		logger.Warn("Nenhuma execução encontrada.")
		return
	}

	// Reutiliza a função de exibir detalhes
	showRunDetails(db, runID, logger)
}

// RunLogs exibe o histórico de execuções.
func RunLogs(logger *report.Logger) {
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err != nil {
		logger.Error("Falha ao abrir banco: %v", err)
		return
	}
	defer db.Close()

	logger.Header("HISTÓRICO DE EXECUÇÕES")

	runs, err := db.GetAllRuns()
	if err != nil {
		logger.Error("Falha ao obter execuções: %v", err)
		return
	}

	if len(runs) == 0 {
		logger.Warn("Nenhuma execução encontrada.")
		return
	}

	table := report.NewTable("Run ID", "Data", "Total", "Sucesso", "Erros", "Taxa")
	for _, r := range runs {
		rate := float64(r.Success) / float64(r.Total) * 100
		table.AddRow(
			Truncate(r.RunID, 25),
			r.StartedAt.Format("02/01/2006 15:04"),
			fmt.Sprintf("%d", r.Total),
			fmt.Sprintf("%d", r.Success),
			fmt.Sprintf("%d", r.Errors),
			fmt.Sprintf("%.1f%%", rate),
		)
	}
	table.Print()

	fmt.Printf("\n")
	logger.Info("Use --log para ver a última execução ou --logs-run=\"TIMESTAMP\" para uma específica")
}

// RunLogsRun exibe detalhes de uma execução específica.
// Aceita run_id completo ou timestamp parcial (ex: "2026-02-05" ou "2026-02-05T10:55")
func RunLogsRun(timestamp string, logger *report.Logger) {
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err != nil {
		logger.Error("Falha ao abrir banco: %v", err)
		return
	}
	defer db.Close()

	// Buscar run_id pelo timestamp (aceita parcial)
	runID, err := db.FindRunByTimestamp(timestamp)
	if err != nil {
		logger.Error("%v", err)
		logger.Info("Use --logs para ver execuções disponíveis")
		return
	}

	showRunDetails(db, runID, logger)
}

// showRunDetails exibe os detalhes de uma execução (usado por --log e --logs-run)
func showRunDetails(db *storage.SQLite, runID string, logger *report.Logger) {
	logger.Header(fmt.Sprintf("DETALHES DA EXECUÇÃO: %s", runID))

	logs, err := db.GetRunLogs(runID)
	if err != nil || len(logs) == 0 {
		logger.Error("Execução não encontrada: %s", runID)
		return
	}

	// Resumo
	var success, errors, withNotes int
	for _, l := range logs {
		if l.Status == "SUCCESS" {
			success++
		} else {
			errors++
		}
		if l.Notes != "" {
			withNotes++
		}
	}

	logger.Info("Total: %d | Sucesso: %d | Erros: %d | Com observações: %d", len(logs), success, errors, withNotes)
	fmt.Println()

	// Tabela de detalhes
	table := report.NewTable("Status", "CNPJ", "Razão Social", "Card ID", "Duração", "Obs")
	for _, l := range logs {
		status := "✓"
		if l.Status == "ERROR" {
			status = "✗"
		}
		cardID := l.CardID
		if cardID == "" {
			cardID = "-"
		}
		obs := ""
		if l.Notes != "" {
			obs = "⚠"
		}
		table.AddRow(
			status,
			l.CNPJ,
			Truncate(l.RazaoSocial, 30),
			cardID,
			fmt.Sprintf("%dms", l.DurationMs),
			obs,
		)
	}
	table.Print()

	// Mostrar observações (patrimônio vazio, etc)
	fmt.Println()
	hasNotes := false
	for _, l := range logs {
		if l.Notes != "" {
			if !hasNotes {
				logger.Warn("OBSERVAÇÕES:")
				hasNotes = true
			}
			fmt.Printf("  ⚠ %s: %s\n", l.CNPJ, l.Notes)
		}
	}

	// Mostrar erros
	hasErrors := false
	for _, l := range logs {
		if l.Status == "ERROR" && l.ErrorMessage != "" {
			if !hasErrors {
				if hasNotes {
					fmt.Println()
				}
				logger.Error("ERROS:")
				hasErrors = true
			}
			fmt.Printf("  ✗ %s: %s\n", l.CNPJ, l.ErrorMessage)
		}
	}
}

// CSVExporter gerencia a exportação de resultados para CSV.
type CSVExporter struct {
	file   *os.File
	writer *csv.Writer
	path   string
}

// NewCSVExporter cria um novo exportador CSV.
func NewCSVExporter(path string) (*CSVExporter, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar arquivo CSV: %w", err)
	}

	// BOM para UTF-8 (compatibilidade Excel)
	file.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(file)
	writer.Comma = ';'

	// Escrever header
	header := []string{"Status", "CNPJ", "Razão Social", "Patrimônio", "Patrimônio Vazio", "Card ID", "Duração (ms)", "Erro", "Timestamp"}
	if err := writer.Write(header); err != nil {
		file.Close()
		return nil, err
	}

	return &CSVExporter{
		file:   file,
		writer: writer,
		path:   path,
	}, nil
}

// WriteResult escreve um resultado no CSV.
func (e *CSVExporter) WriteResult(result pipefy.CardResult) error {
	status := "SUCCESS"
	errMsg := ""
	if !result.Success {
		status = "ERROR"
		if result.Error != nil {
			errMsg = result.Error.Error()
		}
	}

	patrimonioVazio := "Não"
	if result.Fundo.PatrimonioVazio {
		patrimonioVazio = "Sim"
	}

	row := []string{
		status,
		result.Fundo.CNPJ,
		result.Fundo.DenomSocial,
		result.Fundo.PatrimonioLiq,
		patrimonioVazio,
		result.CardID,
		fmt.Sprintf("%d", result.Duration.Milliseconds()),
		errMsg,
		time.Now().Format(time.RFC3339),
	}

	return e.writer.Write(row)
}

// Close fecha o arquivo CSV.
func (e *CSVExporter) Close() error {
	e.writer.Flush()
	return e.file.Close()
}

// Path retorna o caminho do arquivo.
func (e *CSVExporter) Path() string {
	return e.path
}
