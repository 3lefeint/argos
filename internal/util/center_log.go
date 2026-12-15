package util

import "strings"

func CenterText(text string, width int) string {
	if len(text) >= width {
		return text // Text as wide as the line or wider is returned unchanged
	}
	padding := (width - len(text)) / 2
	return strings.Repeat(" ", padding) + text + strings.Repeat(" ", width-len(text)-padding)
}
