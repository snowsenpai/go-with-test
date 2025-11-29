package iteration

import "strings"

func Repeat(character string, cycle int) string {
	var repeated strings.Builder
	for range cycle {
		repeated.WriteString(character)
	}
	return repeated.String()
}