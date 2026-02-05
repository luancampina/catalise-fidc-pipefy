// Package cvm contém a lógica para download e processamento de dados da CVM.
package cvm

// Fundo representa um fundo de investimento da CVM.
type Fundo struct {
	CNPJ              string
	DenomSocial       string
	TipoFundo         string
	Situacao          string
	Gestor            string
	PatrimonioLiq     string // Manter como string para preservar formatação
	PatrimonioVazio   bool   // Indica se o patrimônio original estava vazio
}
