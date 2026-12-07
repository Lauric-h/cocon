package helpers

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func Capitalize(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	first, size := utf8.DecodeRuneInString(value)
	return string(unicode.ToUpper(first)) + value[size:]
}
