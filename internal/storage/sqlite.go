// Package storage contém a lógica de persistência em SQLite.
package storage

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/catalise/fidc-pipefy/internal/cvm"
	"github.com/catalise/fidc-pipefy/internal/pipefy"
	_ "github.com/mattn/go-sqlite3"
)

// SQLite gerencia a conexão com o banco de dados.
type SQLite struct {
	db *sql.DB
}

// NewSQLite cria uma nova conexão com o SQLite.
func NewSQLite(path string) (*SQLite, error) {
	if path == "" {
		path = "./catalise_fundos.db"
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir SQLite: %w", err)
	}

	if err := createTables(db); err != nil {
		db.Close()
		return nil, err
	}

	// Migração: adicionar coluna notes se não existir
	migrateNotes(db)

	return &SQLite{db: db}, nil
}

// migrateNotes adiciona a coluna notes se não existir (para bancos antigos)
func migrateNotes(db *sql.DB) {
	// Verificar se coluna existe
	_, err := db.Exec("SELECT notes FROM execution_logs LIMIT 1")
	if err != nil {
		// Coluna não existe, adicionar
		db.Exec("ALTER TABLE execution_logs ADD COLUMN notes TEXT")
	}
}

// createTables cria as tabelas necessárias.
func createTables(db *sql.DB) error {
	query := `
		-- Snapshots diários dos fundos (série temporal)
		CREATE TABLE IF NOT EXISTS fund_snapshots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cnpj TEXT NOT NULL,
			razao_social TEXT NOT NULL,
			patrimonio_liquido REAL NOT NULL,
			captured_at DATE NOT NULL,
			run_id TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(cnpj, captured_at)
		);
		
		CREATE INDEX IF NOT EXISTS idx_snapshots_cnpj ON fund_snapshots(cnpj);
		CREATE INDEX IF NOT EXISTS idx_snapshots_date ON fund_snapshots(captured_at);
		CREATE INDEX IF NOT EXISTS idx_snapshots_cnpj_date ON fund_snapshots(cnpj, captured_at);

		-- Logs de execução
		CREATE TABLE IF NOT EXISTS execution_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_id TEXT NOT NULL,
			cnpj TEXT NOT NULL,
			razao_social TEXT,
			status TEXT CHECK(status IN ('SUCCESS', 'ERROR')) NOT NULL,
			pipefy_card_id TEXT,
			error_message TEXT,
			notes TEXT,
			duration_ms INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		
		CREATE INDEX IF NOT EXISTS idx_logs_run ON execution_logs(run_id);
		CREATE INDEX IF NOT EXISTS idx_logs_cnpj ON execution_logs(cnpj);
		CREATE INDEX IF NOT EXISTS idx_logs_status ON execution_logs(status);
	`
	_, err := db.Exec(query)
	return err
}

// Close fecha a conexão com o banco.
func (s *SQLite) Close() error {
	return s.db.Close()
}

// ===== INSERÇÃO DE DADOS =====

// SaveSnapshot salva o snapshot diário de um fundo.
func (s *SQLite) SaveSnapshot(runID string, fundo cvm.Fundo) error {
	query := `
		INSERT OR REPLACE INTO fund_snapshots 
		(cnpj, razao_social, patrimonio_liquido, captured_at, run_id)
		VALUES (?, ?, ?, date('now'), ?)
	`

	pl := parsePatrimonio(fundo.PatrimonioLiq)

	_, err := s.db.Exec(query, fundo.CNPJ, fundo.DenomSocial, pl, runID)
	return err
}

// SaveExecutionLog salva o resultado de uma tentativa de criar card.
func (s *SQLite) SaveExecutionLog(runID string, result pipefy.CardResult) error {
	status := "SUCCESS"
	var errMsg *string
	var notes *string

	if !result.Success {
		status = "ERROR"
		if result.Error != nil {
			msg := result.Error.Error()
			errMsg = &msg
		}
	}

	// Registrar se patrimônio estava vazio
	if result.Fundo.PatrimonioVazio {
		n := "Patrimônio vazio (definido como 0)"
		notes = &n
	}

	query := `
		INSERT INTO execution_logs 
		(run_id, cnpj, razao_social, status, pipefy_card_id, error_message, notes, duration_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(query,
		runID,
		result.Fundo.CNPJ,
		result.Fundo.DenomSocial,
		status,
		result.CardID,
		errMsg,
		notes,
		result.Duration.Milliseconds(),
	)

	return err
}

// SaveResult é um alias para SaveExecutionLog (compatibilidade).
func (s *SQLite) SaveResult(runID string, result pipefy.CardResult) error {
	return s.SaveExecutionLog(runID, result)
}

// AlreadyProcessed verifica se um CNPJ já foi processado com sucesso.
func (s *SQLite) AlreadyProcessed(cnpj string) bool {
	query := `SELECT 1 FROM execution_logs WHERE cnpj = ? AND status = 'SUCCESS' LIMIT 1`
	var exists int
	err := s.db.QueryRow(query, cnpj).Scan(&exists)
	return err == nil
}

// ===== QUERIES ANALÍTICAS =====

// FundVariation representa a variação de um fundo.
type FundVariation struct {
	CNPJ         string
	RazaoSocial  string
	PLMinimo     float64
	PLMaximo     float64
	VariacaoPct  float64
	QtdSnapshots int
}

// GetVariacaoPeriodo retorna a variação patrimonial dos fundos no período.
func (s *SQLite) GetVariacaoPeriodo(dias int) ([]FundVariation, error) {
	query := `
		SELECT 
			cnpj,
			razao_social,
			MIN(patrimonio_liquido) as pl_minimo,
			MAX(patrimonio_liquido) as pl_maximo,
			ROUND(
				(MAX(patrimonio_liquido) - MIN(patrimonio_liquido)) 
				/ NULLIF(MIN(patrimonio_liquido), 0) * 100, 
				2
			) as variacao_pct,
			COUNT(*) as qtd_snapshots
		FROM fund_snapshots
		WHERE captured_at >= date('now', ?)
		GROUP BY cnpj
		ORDER BY variacao_pct DESC
	`

	rows, err := s.db.Query(query, fmt.Sprintf("-%d days", dias))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []FundVariation
	for rows.Next() {
		var v FundVariation
		var varPct sql.NullFloat64
		if err := rows.Scan(&v.CNPJ, &v.RazaoSocial, &v.PLMinimo, &v.PLMaximo, &varPct, &v.QtdSnapshots); err != nil {
			return nil, err
		}
		if varPct.Valid {
			v.VariacaoPct = varPct.Float64
		}
		results = append(results, v)
	}

	return results, nil
}

// FundRanking representa um fundo no ranking.
type FundRanking struct {
	CNPJ              string
	RazaoSocial       string
	PatrimonioLiquido float64
	CapturedAt        string
}

// GetRankingLiquidez retorna o ranking de liquidez atual.
func (s *SQLite) GetRankingLiquidez(limit int, ascending bool) ([]FundRanking, error) {
	order := "DESC"
	if ascending {
		order = "ASC"
	}

	query := fmt.Sprintf(`
		SELECT 
			cnpj,
			razao_social,
			patrimonio_liquido,
			captured_at
		FROM fund_snapshots
		WHERE captured_at = (SELECT MAX(captured_at) FROM fund_snapshots)
		ORDER BY patrimonio_liquido %s
		LIMIT ?
	`, order)

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []FundRanking
	for rows.Next() {
		var r FundRanking
		if err := rows.Scan(&r.CNPJ, &r.RazaoSocial, &r.PatrimonioLiquido, &r.CapturedAt); err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}

// MonthlyExtreme representa o mês de maior/menor liquidez.
type MonthlyExtreme struct {
	CNPJ             string
	RazaoSocial      string
	MesMaiorLiquidez string
	PLMaior          float64
	MesMenorLiquidez string
	PLMenor          float64
	Amplitude        float64
}

// GetMesesExtremos retorna os meses de maior e menor liquidez por fundo.
func (s *SQLite) GetMesesExtremos() ([]MonthlyExtreme, error) {
	query := `
		WITH monthly_avg AS (
			SELECT 
				cnpj,
				razao_social,
				strftime('%Y-%m', captured_at) as mes,
				ROUND(AVG(patrimonio_liquido), 2) as pl_medio
			FROM fund_snapshots
			GROUP BY cnpj, strftime('%Y-%m', captured_at)
		),
		ranked AS (
			SELECT 
				cnpj,
				razao_social,
				mes,
				pl_medio,
				ROW_NUMBER() OVER (PARTITION BY cnpj ORDER BY pl_medio DESC) as rank_maior,
				ROW_NUMBER() OVER (PARTITION BY cnpj ORDER BY pl_medio ASC) as rank_menor
			FROM monthly_avg
		)
		SELECT 
			r1.cnpj,
			r1.razao_social,
			r1.mes as mes_maior_liquidez,
			r1.pl_medio as pl_maior,
			r2.mes as mes_menor_liquidez,
			r2.pl_medio as pl_menor,
			ROUND((r1.pl_medio - r2.pl_medio) / NULLIF(r2.pl_medio, 0) * 100, 2) as amplitude
		FROM ranked r1
		JOIN ranked r2 ON r1.cnpj = r2.cnpj
		WHERE r1.rank_maior = 1 AND r2.rank_menor = 1
		ORDER BY amplitude DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MonthlyExtreme
	for rows.Next() {
		var m MonthlyExtreme
		var amplitude sql.NullFloat64
		if err := rows.Scan(&m.CNPJ, &m.RazaoSocial, &m.MesMaiorLiquidez, &m.PLMaior,
			&m.MesMenorLiquidez, &m.PLMenor, &amplitude); err != nil {
			return nil, err
		}
		if amplitude.Valid {
			m.Amplitude = amplitude.Float64
		}
		results = append(results, m)
	}

	return results, nil
}

// FundHistory representa o histórico mensal de um fundo.
type FundHistory struct {
	Mes      string
	PLMinimo float64
	PLMaximo float64
	PLMedio  float64
	Dias     int
}

// GetHistoricoFundo retorna o histórico mensal de um fundo específico.
func (s *SQLite) GetHistoricoFundo(cnpj string) ([]FundHistory, error) {
	query := `
		SELECT 
			strftime('%Y-%m', captured_at) as mes,
			MIN(patrimonio_liquido) as pl_minimo,
			MAX(patrimonio_liquido) as pl_maximo,
			ROUND(AVG(patrimonio_liquido), 2) as pl_medio,
			COUNT(*) as dias_capturados
		FROM fund_snapshots
		WHERE cnpj = ?
		GROUP BY strftime('%Y-%m', captured_at)
		ORDER BY mes
	`

	rows, err := s.db.Query(query, cnpj)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []FundHistory
	for rows.Next() {
		var h FundHistory
		if err := rows.Scan(&h.Mes, &h.PLMinimo, &h.PLMaximo, &h.PLMedio, &h.Dias); err != nil {
			return nil, err
		}
		results = append(results, h)
	}

	return results, nil
}

// MonthlyTrend representa a tendência mensal do patrimônio total.
type MonthlyTrend struct {
	Mes           string
	PLTotal       float64
	PLMesAnterior *float64
	VariacaoPct   *float64
}

// GetTendenciaMensal retorna a evolução mês a mês do patrimônio total.
func (s *SQLite) GetTendenciaMensal() ([]MonthlyTrend, error) {
	query := `
		WITH monthly_total AS (
			SELECT 
				strftime('%Y-%m', captured_at) as mes,
				SUM(patrimonio_liquido) as pl_total
			FROM fund_snapshots
			WHERE captured_at IN (
				SELECT MAX(captured_at) 
				FROM fund_snapshots 
				GROUP BY strftime('%Y-%m', captured_at)
			)
			GROUP BY strftime('%Y-%m', captured_at)
		)
		SELECT 
			mes,
			pl_total,
			LAG(pl_total) OVER (ORDER BY mes) as pl_mes_anterior,
			ROUND(
				(pl_total - LAG(pl_total) OVER (ORDER BY mes)) 
				/ NULLIF(LAG(pl_total) OVER (ORDER BY mes), 0) * 100, 
				2
			) as variacao_pct
		FROM monthly_total
		ORDER BY mes
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MonthlyTrend
	for rows.Next() {
		var t MonthlyTrend
		var plAnt, varPct sql.NullFloat64
		if err := rows.Scan(&t.Mes, &t.PLTotal, &plAnt, &varPct); err != nil {
			return nil, err
		}
		if plAnt.Valid {
			t.PLMesAnterior = &plAnt.Float64
		}
		if varPct.Valid {
			t.VariacaoPct = &varPct.Float64
		}
		results = append(results, t)
	}

	return results, nil
}

// ExecutionSummary representa o resumo de uma execução.
type ExecutionSummary struct {
	RunID         string
	Total         int
	Success       int
	Errors        int
	AvgDurationMs int
	StartedAt     time.Time
	FinishedAt    time.Time
}

// GetLastRunSummary retorna o resumo da última execução.
func (s *SQLite) GetLastRunSummary() (*ExecutionSummary, error) {
	query := `
		SELECT 
			run_id,
			COUNT(*) as total,
			SUM(CASE WHEN status = 'SUCCESS' THEN 1 ELSE 0 END) as sucesso,
			SUM(CASE WHEN status = 'ERROR' THEN 1 ELSE 0 END) as erros,
			ROUND(AVG(duration_ms), 0) as avg_duration_ms,
			MIN(created_at) as inicio,
			MAX(created_at) as fim
		FROM execution_logs
		WHERE run_id = (SELECT run_id FROM execution_logs ORDER BY created_at DESC LIMIT 1)
		GROUP BY run_id
	`

	var summary ExecutionSummary
	var avgDur sql.NullInt64
	err := s.db.QueryRow(query).Scan(
		&summary.RunID, &summary.Total, &summary.Success, &summary.Errors,
		&avgDur, &summary.StartedAt, &summary.FinishedAt,
	)
	if err != nil {
		return nil, err
	}
	if avgDur.Valid {
		summary.AvgDurationMs = int(avgDur.Int64)
	}

	return &summary, nil
}

// OverallStats representa estatísticas gerais.
type OverallStats struct {
	TotalFundos      int
	PatrimonioTotal  float64
	TotalSnapshots   int
	PrimeiroSnapshot string
	UltimoSnapshot   string
}

// GetOverallStats retorna estatísticas gerais.
func (s *SQLite) GetOverallStats() (*OverallStats, error) {
	query := `
		SELECT 
			COUNT(DISTINCT cnpj) as total_fundos,
			(SELECT COALESCE(SUM(patrimonio_liquido), 0) FROM fund_snapshots 
			 WHERE captured_at = (SELECT MAX(captured_at) FROM fund_snapshots)) as pl_total,
			COUNT(*) as total_snapshots,
			COALESCE(MIN(captured_at), '') as primeiro,
			COALESCE(MAX(captured_at), '') as ultimo
		FROM fund_snapshots
	`

	var stats OverallStats
	err := s.db.QueryRow(query).Scan(
		&stats.TotalFundos, &stats.PatrimonioTotal, &stats.TotalSnapshots,
		&stats.PrimeiroSnapshot, &stats.UltimoSnapshot,
	)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

// parsePatrimonio converte string de patrimônio para float.
func parsePatrimonio(s string) float64 {
	// Remove pontos de milhar e troca vírgula por ponto
	// "1.234.567,89" -> 1234567.89
	s = strings.ReplaceAll(s, ".", "")
	s = strings.ReplaceAll(s, ",", ".")

	val, _ := strconv.ParseFloat(s, 64)
	return val
}

// RunSummary representa o resumo de uma execução para listagem.
type RunSummary struct {
	RunID     string
	Total     int
	Success   int
	Errors    int
	StartedAt time.Time
}

// GetAllRuns retorna todas as execuções.
func (s *SQLite) GetAllRuns() ([]RunSummary, error) {
	query := `
		SELECT 
			run_id,
			COUNT(*) as total,
			SUM(CASE WHEN status = 'SUCCESS' THEN 1 ELSE 0 END) as sucesso,
			SUM(CASE WHEN status = 'ERROR' THEN 1 ELSE 0 END) as erros,
			MIN(created_at) as inicio
		FROM execution_logs
		GROUP BY run_id
		ORDER BY inicio DESC
		LIMIT 50
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []RunSummary
	for rows.Next() {
		var r RunSummary
		var startedAtStr string
		if err := rows.Scan(&r.RunID, &r.Total, &r.Success, &r.Errors, &startedAtStr); err != nil {
			return nil, err
		}
		// Parse datetime string from SQLite
		r.StartedAt, _ = time.Parse("2006-01-02 15:04:05", startedAtStr)
		results = append(results, r)
	}

	return results, nil
}

// GetLastRunID retorna o run_id da última execução.
func (s *SQLite) GetLastRunID() (string, error) {
	query := `SELECT run_id FROM execution_logs ORDER BY created_at DESC LIMIT 1`
	var runID string
	err := s.db.QueryRow(query).Scan(&runID)
	if err != nil {
		return "", err
	}
	return runID, nil
}

// FindRunByTimestamp busca um run_id que corresponda a um timestamp parcial.
// Aceita formatos como: "2026-02-05", "2026-02-05T10", "2026-02-05T10:55"
func (s *SQLite) FindRunByTimestamp(partial string) (string, error) {
	// Primeiro tenta match exato
	query := `SELECT run_id FROM execution_logs WHERE run_id = ? LIMIT 1`
	var runID string
	err := s.db.QueryRow(query, partial).Scan(&runID)
	if err == nil {
		return runID, nil
	}

	// Se não encontrou, tenta buscar por prefixo (LIKE)
	query = `SELECT DISTINCT run_id FROM execution_logs WHERE run_id LIKE ? ORDER BY created_at DESC LIMIT 1`
	err = s.db.QueryRow(query, partial+"%").Scan(&runID)
	if err != nil {
		return "", fmt.Errorf("nenhuma execução encontrada com timestamp: %s", partial)
	}
	return runID, nil
}

// LogEntry representa uma entrada de log individual.
type LogEntry struct {
	ID           int
	RunID        string
	CNPJ         string
	RazaoSocial  string
	Status       string
	CardID       string
	ErrorMessage string
	Notes        string
	DurationMs   int
	CreatedAt    time.Time
}

// GetRunLogs retorna os logs de uma execução específica.
func (s *SQLite) GetRunLogs(runID string) ([]LogEntry, error) {
	query := `
		SELECT 
			id,
			run_id,
			cnpj,
			COALESCE(razao_social, '') as razao_social,
			status,
			COALESCE(pipefy_card_id, '') as pipefy_card_id,
			COALESCE(error_message, '') as error_message,
			COALESCE(notes, '') as notes,
			COALESCE(duration_ms, 0) as duration_ms,
			created_at
		FROM execution_logs
		WHERE run_id = ?
		ORDER BY created_at
	`

	rows, err := s.db.Query(query, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []LogEntry
	for rows.Next() {
		var l LogEntry
		var createdAtStr string
		if err := rows.Scan(&l.ID, &l.RunID, &l.CNPJ, &l.RazaoSocial, &l.Status,
			&l.CardID, &l.ErrorMessage, &l.Notes, &l.DurationMs, &createdAtStr); err != nil {
			return nil, err
		}
		l.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		results = append(results, l)
	}

	return results, nil
}
