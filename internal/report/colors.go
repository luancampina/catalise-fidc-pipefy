// Package report contém funções para formatação de output no terminal.
package report

import (
	"os"
	"runtime"
)

// Códigos de cores ANSI
const (
	// Reset
	Reset = "\033[0m"

	// Regular colors
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	// Bold colors
	BoldRed     = "\033[1;31m"
	BoldGreen   = "\033[1;32m"
	BoldYellow  = "\033[1;33m"
	BoldBlue    = "\033[1;34m"
	BoldMagenta = "\033[1;35m"
	BoldCyan    = "\033[1;36m"
	BoldWhite   = "\033[1;37m"

	// Background colors
	BgRed    = "\033[41m"
	BgGreen  = "\033[42m"
	BgYellow = "\033[43m"
)

// Prefixos padronizados para logs
var (
	PrefixInfo  = BoldBlue + "[INFO]" + Reset
	PrefixOK    = BoldGreen + "[OK]" + Reset
	PrefixWarn  = BoldYellow + "[WARN]" + Reset
	PrefixError = BoldRed + "[ERRO]" + Reset
	PrefixDry   = BoldMagenta + "[DRY]" + Reset
)

// UseColors indica se o terminal suporta cores
var UseColors = true

func init() {
	// Desabilitar cores se não for terminal ou se a variável NO_COLOR estiver definida
	if os.Getenv("NO_COLOR") != "" {
		UseColors = false
		disableColors()
		return
	}

	if runtime.GOOS == "windows" {
		// Windows 10+ suporta ANSI, mas versões antigas não
		// Simplificação: assumir que suporta
	}

	// Verificar se stdout é um terminal
	if fileInfo, _ := os.Stdout.Stat(); (fileInfo.Mode() & os.ModeCharDevice) == 0 {
		UseColors = false
		disableColors()
	}
}

// disableColors remove todas as cores quando não suportado
func disableColors() {
	PrefixInfo = "[INFO]"
	PrefixOK = "[OK]"
	PrefixWarn = "[WARN]"
	PrefixError = "[ERRO]"
	PrefixDry = "[DRY]"
}

// Colorize aplica cor ao texto se cores estiverem habilitadas
func Colorize(color, text string) string {
	if !UseColors {
		return text
	}
	return color + text + Reset
}
