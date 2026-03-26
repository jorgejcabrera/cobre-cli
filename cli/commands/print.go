package commands

import "os"

var noColor = os.Getenv("NO_COLOR") != ""

func colorCyan(s string) string {
	if noColor {
		return s
	}
	return "\033[36m" + s + "\033[0m"
}

func colorDim(s string) string {
	if noColor {
		return s
	}
	return "\033[2m" + s + "\033[0m"
}

func colorBold(s string) string {
	if noColor {
		return s
	}
	return "\033[1m" + s + "\033[0m"
}
