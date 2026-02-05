// Package cmd contém a lógica de linha de comando.
package cmd

import (
	"flag"
	"fmt"
)

// CLIFlags representa as flags da linha de comando.
type CLIFlags struct {
	// Helpers
	Help       bool
	ListFields bool
	ClearCards bool
	PreviewCSV bool
	TestCard   bool
	DryRun     bool

	// Analytics
	Stats         bool
	StatsFund     string
	StatsExtremes bool
	StatsRanking  bool
	StatsTrend    bool

	// Logs
	Log       bool   // Singular: mostra última execução
	Logs      bool   // Plural: lista todas as execuções
	LogsRunID string // Detalhes de uma execução específica (suporta timestamp parcial)

	// Export
	ExportCSV string

	// Config
	Workers int
	Verbose bool
}

// ParseFlags analisa as flags da linha de comando.
func ParseFlags() *CLIFlags {
	flags := &CLIFlags{}

	flag.BoolVar(&flags.Help, "help", false, "Mostra esta ajuda")
	flag.BoolVar(&flags.Help, "h", false, "Mostra esta ajuda (shorthand)")

	flag.BoolVar(&flags.ListFields, "list-fields", false, "Lista campos do Pipe com IDs")
	flag.BoolVar(&flags.ClearCards, "clear-cards", false, "Remove todos os cards do Pipe")
	flag.BoolVar(&flags.PreviewCSV, "preview-csv", false, "Preview dos dados filtrados da CVM")
	flag.BoolVar(&flags.TestCard, "test-card", false, "Cria um card de teste e deleta")
	flag.BoolVar(&flags.DryRun, "dry-run", false, "Simula execução sem criar cards")

	flag.BoolVar(&flags.Stats, "stats", false, "Estatísticas gerais dos fundos")
	flag.StringVar(&flags.StatsFund, "stats-fund", "", "Histórico de um fundo específico (CNPJ)")
	flag.BoolVar(&flags.StatsExtremes, "stats-extremes", false, "Meses de maior/menor liquidez por fundo")
	flag.BoolVar(&flags.StatsRanking, "stats-ranking", false, "Ranking de liquidez")
	flag.BoolVar(&flags.StatsTrend, "stats-trend", false, "Tendência mensal do patrimônio total")

	flag.BoolVar(&flags.Log, "log", false, "Exibe detalhes da última execução")
	flag.BoolVar(&flags.Logs, "logs", false, "Exibe histórico de execuções")
	flag.StringVar(&flags.LogsRunID, "logs-run", "", "Exibe detalhes de uma execução (aceita timestamp parcial: 2026-02-05 ou 2026-02-05T10:55)")

	flag.StringVar(&flags.ExportCSV, "export-csv", "", "Exporta resultado da execução para CSV (caminho do arquivo)")

	flag.IntVar(&flags.Workers, "workers", 5, "Número de workers paralelos")
	flag.BoolVar(&flags.Verbose, "verbose", false, "Logs detalhados")
	flag.BoolVar(&flags.Verbose, "v", false, "Logs detalhados (shorthand)")

	flag.Parse()

	return flags
}

// PrintHelp exibe a mensagem de ajuda.
func PrintHelp() {
	fmt.Println(`
Catálise FIDC → Pipefy
======================

Ferramenta para ingestão de fundos FIDC da CVM e criação de cards no Pipefy.

USO:
    catalise-fidc-pipefy [flags]

EXECUÇÃO PRINCIPAL:
    catalise-fidc-pipefy              Executa ingestão completa
    catalise-fidc-pipefy --workers=10 Executa com 10 workers paralelos
    catalise-fidc-pipefy --dry-run    Simula sem criar cards

HELPERS:
    --list-fields    Lista campos do Pipe (para configurar .env)
    --clear-cards    Remove todos os cards do Pipe
    --preview-csv    Mostra preview dos dados filtrados
    --test-card      Testa integração criando/deletando card

ANALYTICS:
    --stats              Estatísticas gerais dos fundos
    --stats-fund=CNPJ    Histórico de um fundo específico
    --stats-extremes     Meses de maior/menor liquidez por fundo
    --stats-ranking      Ranking de liquidez (maior/menor)
    --stats-trend        Tendência mensal do patrimônio total

LOGS:
    --log                Exibe detalhes da última execução
    --logs               Exibe histórico de todas as execuções
    --logs-run=TIMESTAMP Detalhes de uma execução (aceita parcial: 2026-02-05)

EXPORT:
    --export-csv=PATH    Exporta resultado da execução para CSV

FLAGS:
    --workers=N      Número de workers paralelos (default: 5)
    --verbose, -v    Logs mais detalhados
    --help, -h       Mostra esta ajuda

VARIÁVEIS DE AMBIENTE:
    PIPEFY_TOKEN              Token de autenticação (obrigatório)
    PIPEFY_PIPE_ID            ID do Pipe de destino (obrigatório)
    PIPEFY_FIELD_RAZAO_SOCIAL ID do campo Razão Social
    PIPEFY_FIELD_CNPJ         ID do campo CNPJ
    PIPEFY_FIELD_PATRIMONIO   ID do campo Patrimônio
    CVM_URL                   URL do ZIP da CVM (tem default)
    DB_PATH                   Caminho do SQLite (default: ./catalise_fundos.db)

EXEMPLOS:
    # Workflow recomendado
    catalise-fidc-pipefy --list-fields    # 1. Obter IDs
    catalise-fidc-pipefy --preview-csv    # 2. Verificar dados
    catalise-fidc-pipefy --test-card      # 3. Testar integração
    catalise-fidc-pipefy --dry-run        # 4. Simular
    catalise-fidc-pipefy --workers=10     # 5. Executar!

    # Analytics (após algumas execuções)
    catalise-fidc-pipefy --stats
    catalise-fidc-pipefy --stats-extremes
    catalise-fidc-pipefy --stats-fund="12.345.678/0001-90"
`)
}
