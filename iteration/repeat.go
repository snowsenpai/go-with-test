package iteration

import "strings"

func Repeat(character string, cycle int) string {
	repeated := strings.Repeat(character, cycle)
	return  repeated
}