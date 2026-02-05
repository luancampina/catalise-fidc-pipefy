package report

import (
	"fmt"
	"strings"
)

// Logger gerencia a saída formatada no terminal.
type Logger struct {
	Verbose bool
}

// NewLogger cria um novo logger.
func NewLogger(verbose bool) *Logger {
	return &Logger{Verbose: verbose}
}

// Info exibe uma mensagem informativa.
func (l *Logger) Info(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s %s\n", PrefixInfo, msg)
}

// OK exibe uma mensagem de sucesso.
func (l *Logger) OK(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s   %s\n", PrefixOK, msg)
}

// Warn exibe uma mensagem de aviso.
func (l *Logger) Warn(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s %s\n", PrefixWarn, msg)
}

// Error exibe uma mensagem de erro.
func (l *Logger) Error(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s %s\n", PrefixError, msg)
}

// Dry exibe uma mensagem de dry-run.
func (l *Logger) Dry(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s %s\n", PrefixDry, msg)
}

// Debug exibe uma mensagem de debug (apenas em modo verbose).
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.Verbose {
		msg := fmt.Sprintf(format, args...)
		fmt.Printf("%s[DEBUG]%s %s\n", Cyan, Reset, msg)
	}
}

// Header exibe um cabeçalho destacado.
func (l *Logger) Header(title string) {
	line := "================================================"
	fmt.Printf("%s %s\n", PrefixInfo, line)
	fmt.Printf("%s %s\n", PrefixInfo, title)
	fmt.Printf("%s %s\n", PrefixInfo, line)
}

// Separator exibe uma linha separadora.
func (l *Logger) Separator() {
	fmt.Printf("%s ------------------------------------------------\n", PrefixInfo)
}

// Progress exibe uma barra de progresso.
func (l *Logger) Progress(current, total int, item string) {
	pct := float64(current) / float64(total) * 100
	fmt.Printf("\r%s [%3.0f%%] Processando %d/%d: %s",
		PrefixInfo, pct, current, total, truncate(item, 40))
}

// ProgressDone finaliza a barra de progresso.
func (l *Logger) ProgressDone() {
	fmt.Println() // Nova linha após progress
}

// truncate trunca uma string para o tamanho máximo especificado.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s + strings.Repeat(" ", maxLen-len(s))
	}
	return s[:maxLen-3] + "..."
}
