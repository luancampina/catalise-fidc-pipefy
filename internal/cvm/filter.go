package cvm

import "strings"

// Constantes de filtro
const (
	FilterTipoFundo = "FIDC"
	FilterSituacao  = "EM FUNCIONAMENTO NORMAL"
	FilterGestor    = "CATÁLISE INVESTIMENTOS LTDA."
)

// FilterFundosCatalise aplica todos os filtros e retorna os fundos Catálise.
func FilterFundosCatalise(fundos []Fundo) []Fundo {
	var result []Fundo

	for _, f := range fundos {
		if !matchesTipoFundo(f) {
			continue
		}
		if !matchesSituacao(f) {
			continue
		}
		if !matchesGestor(f) {
			continue
		}
		result = append(result, f)
	}

	return result
}

// matchesTipoFundo verifica se o fundo é do tipo FIDC.
func matchesTipoFundo(f Fundo) bool {
	return strings.EqualFold(f.TipoFundo, FilterTipoFundo)
}

// matchesSituacao verifica se o fundo está em funcionamento normal.
func matchesSituacao(f Fundo) bool {
	return strings.EqualFold(f.Situacao, FilterSituacao)
}

// matchesGestor verifica se o fundo é gerido pela Catálise.
func matchesGestor(f Fundo) bool {
	return strings.EqualFold(f.Gestor, FilterGestor)
}

// FilterStats contém estatísticas intermediárias do filtro.
type FilterStats struct {
	Total       int
	AfterTipo   int
	AfterSit    int
	AfterGestor int
}

// FilterFundosCataliseWithStats aplica filtros e retorna estatísticas.
func FilterFundosCataliseWithStats(fundos []Fundo) ([]Fundo, FilterStats) {
	stats := FilterStats{Total: len(fundos)}

	// Filtro 1: Tipo FIDC
	var afterTipo []Fundo
	for _, f := range fundos {
		if matchesTipoFundo(f) {
			afterTipo = append(afterTipo, f)
		}
	}
	stats.AfterTipo = len(afterTipo)

	// Filtro 2: Situação
	var afterSit []Fundo
	for _, f := range afterTipo {
		if matchesSituacao(f) {
			afterSit = append(afterSit, f)
		}
	}
	stats.AfterSit = len(afterSit)

	// Filtro 3: Gestor
	var afterGestor []Fundo
	for _, f := range afterSit {
		if matchesGestor(f) {
			afterGestor = append(afterGestor, f)
		}
	}
	stats.AfterGestor = len(afterGestor)

	return afterGestor, stats
}
