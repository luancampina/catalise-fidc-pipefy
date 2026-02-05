// Catálise FIDC → Pipefy
// Ferramenta de automação para coletar dados de fundos FIDC da CVM
// e criar cards no Pipefy via API GraphQL.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/catalise/fidc-pipefy/cmd"
	"github.com/catalise/fidc-pipefy/internal/cvm"
	"github.com/catalise/fidc-pipefy/internal/pipefy"
	"github.com/catalise/fidc-pipefy/internal/report"
	"github.com/catalise/fidc-pipefy/internal/storage"
	"github.com/joho/godotenv"
)

func main() {
	// Carregar .env
	if err := godotenv.Load(); err != nil {
		fmt.Println("[WARN] Arquivo .env não encontrado, usando variáveis de ambiente")
	}

	// Parse flags
	flags := cmd.ParseFlags()
	logger := report.NewLogger(flags.Verbose)

	// Routing baseado em flags
	switch {
	case flags.Help:
		cmd.PrintHelp()
		return

	case flags.ListFields:
		runListFields(logger)
		return

	case flags.ClearCards:
		runClearCards(logger)
		return

	case flags.PreviewCSV:
		runPreviewCSV(logger)
		return

	case flags.TestCard:
		runTestCard(logger)
		return

	case flags.Stats:
		cmd.RunStats(logger)
		return

	case flags.StatsFund != "":
		cmd.RunStatsFund(flags.StatsFund, logger)
		return

	case flags.StatsExtremes:
		cmd.RunStatsExtremes(logger)
		return

	case flags.StatsRanking:
		cmd.RunStatsRanking(logger)
		return

	case flags.StatsTrend:
		cmd.RunStatsTrend(logger)
		return

	case flags.Log:
		cmd.RunLastLog(logger)
		return

	case flags.Logs:
		cmd.RunLogs(logger)
		return

	case flags.LogsRunID != "":
		cmd.RunLogsRun(flags.LogsRunID, logger)
		return

	default:
		runMainPipeline(flags, logger)
	}
}

func runMainPipeline(flags *cmd.CLIFlags, logger *report.Logger) {
	startTime := time.Now()
	runID := startTime.Format(time.RFC3339)

	logger.Header("Catálise FIDC → Pipefy - Iniciando execução")
	logger.Info("Workers: %d | Verbose: %v | DryRun: %v | CSV: %v",
		flags.Workers, flags.Verbose, flags.DryRun, flags.ExportCSV != "")

	// 1. Download e parse
	logger.Separator()
	logger.Info("Baixando dados da CVM...")

	fundos, err := cvm.DownloadAndParseFundos(os.Getenv("CVM_URL"))
	if err != nil {
		logger.Error("Falha no download: %v", err)
		os.Exit(1)
	}
	logger.Info("Total de fundos no arquivo: %d", len(fundos))

	// 2. Filtrar com estatísticas
	logger.Info("Aplicando filtros...")
	filtered, stats := cvm.FilterFundosCataliseWithStats(fundos)
	logger.Info("  → Tipo FIDC: %d fundos", stats.AfterTipo)
	logger.Info("  → Em funcionamento: %d fundos", stats.AfterSit)
	logger.Info("  → Gestor Catálise: %d fundos", stats.AfterGestor)

	if len(filtered) == 0 {
		logger.Warn("Nenhum fundo encontrado após filtros!")
		return
	}

	// 3. Salvar snapshots no SQLite
	db, err := storage.NewSQLite(os.Getenv("DB_PATH"))
	if err == nil {
		defer db.Close()
		for _, f := range filtered {
			db.SaveSnapshot(runID, f)
		}
		logger.Debug("Snapshots salvos no SQLite")
	}

	// 4. Criar cards
	logger.Separator()

	if flags.DryRun {
		runDryRun(filtered, logger)
		return
	}

	logger.Info("Criando cards no Pipefy...")

	client := pipefy.NewClientFromEnv()
	if err := client.Validate(); err != nil {
		logger.Error("Configuração inválida: %v", err)
		os.Exit(1)
	}

	results := client.CreateCardsParallel(filtered, flags.Workers)

	// 5. Inicializar CSV exporter se solicitado
	var csvExporter *cmd.CSVExporter
	if flags.ExportCSV != "" {
		var err error
		csvExporter, err = cmd.NewCSVExporter(flags.ExportCSV)
		if err != nil {
			logger.Error("Falha ao criar CSV: %v", err)
		} else {
			defer csvExporter.Close()
		}
	}

	// 6. Processar resultados
	var successCount, failCount int
	for _, r := range results {
		if r.Success {
			successCount++
			logger.OK("[W%02d] %s → Card #%s (%dms)",
				r.WorkerID, cmd.Truncate(r.Fundo.DenomSocial, 35), r.CardID, r.Duration.Milliseconds())
		} else {
			failCount++
			logger.Error("[W%02d] %s: %v",
				r.WorkerID, cmd.Truncate(r.Fundo.DenomSocial, 35), r.Error)
		}

		// Escrever no CSV
		if csvExporter != nil {
			csvExporter.WriteResult(r)
		}
	}

	// 7. Salvar logs de execução
	if db != nil {
		for _, r := range results {
			db.SaveResult(runID, r)
		}
		logger.Info("Log salvo em: %s", getEnvOrDefault("DB_PATH", "./catalise_fundos.db"))
	}

	// Informar sobre CSV
	if csvExporter != nil {
		logger.Info("CSV exportado para: %s", csvExporter.Path())
	}

	// 8. Relatório final
	summary := &report.ExecutionSummary{
		RunID:        runID,
		StartTime:    startTime,
		EndTime:      time.Now(),
		TotalFundos:  len(filtered),
		CardsCreated: successCount,
		CardsFailed:  failCount,
		Workers:      flags.Workers,
	}
	summary.Print(logger)

	logger.Info("✅ Execução finalizada!")
}

func runListFields(logger *report.Logger) {
	client := pipefy.NewClientFromEnv()
	if err := client.Validate(); err != nil {
		logger.Error("Configuração inválida: %v", err)
		os.Exit(1)
	}

	if err := client.ListFieldsHelper(logger); err != nil {
		logger.Error("Falha: %v", err)
		os.Exit(1)
	}
}

func runClearCards(logger *report.Logger) {
	client := pipefy.NewClientFromEnv()
	if err := client.Validate(); err != nil {
		logger.Error("Configuração inválida: %v", err)
		os.Exit(1)
	}

	if err := client.ClearCardsHelper(logger); err != nil {
		logger.Error("Falha: %v", err)
		os.Exit(1)
	}
}

func runTestCard(logger *report.Logger) {
	client := pipefy.NewClientFromEnv()
	if err := client.Validate(); err != nil {
		logger.Error("Configuração inválida: %v", err)
		os.Exit(1)
	}

	if err := client.TestCardHelper(logger); err != nil {
		logger.Error("Falha: %v", err)
		os.Exit(1)
	}
}

func runPreviewCSV(logger *report.Logger) {
	logger.Info("Baixando dados da CVM...")

	fundos, err := cvm.DownloadAndParseFundos(os.Getenv("CVM_URL"))
	if err != nil {
		logger.Error("Falha no download: %v", err)
		os.Exit(1)
	}

	logger.Info("Processando CSV...")
	filtered, stats := cvm.FilterFundosCataliseWithStats(fundos)

	// Contar fundos com patrimônio vazio
	var patrimonioVazioCount int
	for _, f := range filtered {
		if f.PatrimonioVazio {
			patrimonioVazioCount++
		}
	}

	logger.Info("Estatísticas de filtro:")
	logger.Info("  → Total no arquivo: %d", stats.Total)
	logger.Info("  → Após filtro FIDC: %d", stats.AfterTipo)
	logger.Info("  → Após filtro situação: %d", stats.AfterSit)
	logger.Info("  → Após filtro gestor: %d", stats.AfterGestor)
	if patrimonioVazioCount > 0 {
		logger.Warn("  ⚠ Patrimônio vazio (definido como 0): %d", patrimonioVazioCount)
	}

	fmt.Println()
	logger.Info("Preview dos fundos filtrados (%d total):", len(filtered))
	fmt.Println()

	table := report.NewTable("#", "Razão Social", "CNPJ", "Patrimônio", "Obs")

	// Mostrar até 20 registros
	limit := len(filtered)
	if limit > 20 {
		limit = 20
	}

	for i := 0; i < limit; i++ {
		f := filtered[i]
		obs := ""
		if f.PatrimonioVazio {
			obs = "⚠ vazio"
		}
		table.AddRow(
			fmt.Sprintf("%d", i+1),
			cmd.Truncate(f.DenomSocial, 35),
			f.CNPJ,
			f.PatrimonioLiq,
			obs,
		)
	}
	table.Print()

	if len(filtered) > 20 {
		fmt.Printf("\n... e mais %d fundos\n", len(filtered)-20)
	}

	fmt.Println()
	logger.Info("Total: %d fundos prontos para importação", len(filtered))
}

func runDryRun(fundos []cvm.Fundo, logger *report.Logger) {
	logger.Info("🔍 Modo DRY-RUN ativado (nenhum card será criado)")
	fmt.Println()

	for i, f := range fundos {
		logger.Dry("Card #%d: %s", i+1, f.DenomSocial)
		fmt.Printf("      CNPJ: %s\n", f.CNPJ)
		fmt.Printf("      Patrimônio: %s\n", f.PatrimonioLiq)
		fmt.Println()

		// Limitar output para não sobrecarregar o terminal
		if i >= 9 {
			logger.Info("... e mais %d fundos", len(fundos)-10)
			break
		}
	}

	logger.Separator()
	logger.Info("RESUMO DRY-RUN")
	logger.Info("Cards que seriam criados: %d", len(fundos))
	logger.Info("Execute sem --dry-run para criar")
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
