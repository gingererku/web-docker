package main

import (
	"strings"
)

func generateASCII(text string, banner []string) (string, bool) {
	var sb strings.Builder
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if isAllNewlines(text) {
		for i := 0; i < len(text); i++ {
			sb.WriteString("\n")
		}
		return sb.String(), true
	}

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if line == "" {
			sb.WriteString("\n")
		} else {
			for i := 0; i < 8; i++ {
				for _, ch := range line {

					if ch < 32 || ch > 126 {
						return "", false
					}
					pos := (int(ch) - 32) * 9
					if pos+i < len(banner) {
						sb.WriteString(banner[pos+i+1])
					}
				}
				sb.WriteString("\n")
			}
		}
	}
	return sb.String(), true
}

func isAllNewlines(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, ch := range s {
		if ch != '\n' {
			return false
		}
	}
	return true
}
