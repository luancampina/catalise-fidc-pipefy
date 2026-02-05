package cvm

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
)

const (
	// DefaultCVMURL é a URL padrão do ZIP da CVM
	DefaultCVMURL = "https://dados.cvm.gov.br/dados/FI/CAD/DADOS/registro_fundo_classe.zip"
	// MaxRetries é o número máximo de tentativas de download
	MaxRetries = 3
	// RetryDelay é o delay inicial entre tentativas
	RetryDelay = 2 * time.Second
)

// DownloadAndParseFundos baixa e processa o arquivo ZIP da CVM.
func DownloadAndParseFundos(url string) ([]Fundo, error) {
	if url == "" {
		url = DefaultCVMURL
	}

	var zipData []byte
	var err error

	// Retry com backoff exponencial
	for attempt := 1; attempt <= MaxRetries; attempt++ {
		zipData, err = downloadZip(url)
		if err == nil {
			break
		}

		if attempt < MaxRetries {
			delay := RetryDelay * time.Duration(attempt)
			fmt.Printf("[WARN] Tentativa %d falhou, aguardando %v...\n", attempt, delay)
			time.Sleep(delay)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("falha após %d tentativas: %w", MaxRetries, err)
	}

	return parseZipContent(zipData)
}

// downloadZip faz o download do arquivo ZIP.
func downloadZip(url string) ([]byte, error) {
	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("erro no HTTP GET: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code inesperado: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// parseZipContent extrai e processa o CSV do ZIP em memória.
func parseZipContent(zipData []byte) ([]Fundo, error) {
	zipReader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir ZIP: %w", err)
	}

	// Encontrar registro_fundo.csv
	var csvFile *zip.File
	for _, f := range zipReader.File {
		if strings.Contains(f.Name, "registro_fundo.csv") {
			csvFile = f
			break
		}
	}

	if csvFile == nil {
		return nil, fmt.Errorf("arquivo registro_fundo.csv não encontrado no ZIP")
	}

	// Abrir e converter encoding
	rc, err := csvFile.Open()
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir CSV: %w", err)
	}
	defer rc.Close()

	// Converter Latin-1 para UTF-8
	decoder := charmap.ISO8859_1.NewDecoder()
	utf8Reader := decoder.Reader(rc)

	// Parse CSV
	csvReader := csv.NewReader(utf8Reader)
	csvReader.Comma = ';'
	csvReader.LazyQuotes = true

	return parseCSVRecords(csvReader)
}

// parseCSVRecords processa os registros do CSV.
func parseCSVRecords(reader *csv.Reader) ([]Fundo, error) {
	// Ler header
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("erro ao ler headers: %w", err)
	}

	// Mapear índices das colunas
	colIndex := make(map[string]int)
	for i, h := range headers {
		colIndex[strings.TrimSpace(strings.ToUpper(h))] = i
	}

	// Validar colunas necessárias (nomes em uppercase, conforme transformação do header)
	required := []string{"CNPJ_FUNDO", "DENOMINACAO_SOCIAL", "TIPO_FUNDO", "SITUACAO", "GESTOR", "PATRIMONIO_LIQUIDO"}
	for _, col := range required {
		if _, ok := colIndex[col]; !ok {
			return nil, fmt.Errorf("coluna obrigatória não encontrada: %s", col)
		}
	}

	// Ler registros
	var fundos []Fundo
	lineNum := 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Log e pula linha inválida
			fmt.Printf("[WARN] Linha %d inválida, pulando: %v\n", lineNum, err)
			lineNum++
			continue
		}

		patrimonio := getString(record, colIndex, "PATRIMONIO_LIQUIDO")
		patrimonioVazio := patrimonio == ""
		if patrimonioVazio {
			patrimonio = "0"
		}

		fundo := Fundo{
			CNPJ:            getString(record, colIndex, "CNPJ_FUNDO"),
			DenomSocial:     getString(record, colIndex, "DENOMINACAO_SOCIAL"),
			TipoFundo:       getString(record, colIndex, "TIPO_FUNDO"),
			Situacao:        getString(record, colIndex, "SITUACAO"),
			Gestor:          getString(record, colIndex, "GESTOR"),
			PatrimonioLiq:   patrimonio,
			PatrimonioVazio: patrimonioVazio,
		}

		fundos = append(fundos, fundo)
		lineNum++
	}

	return fundos, nil
}

// getString obtém o valor de uma coluna pelo nome.
func getString(record []string, colIndex map[string]int, column string) string {
	if idx, ok := colIndex[column]; ok && idx < len(record) {
		return strings.TrimSpace(record[idx])
	}
	return ""
}
