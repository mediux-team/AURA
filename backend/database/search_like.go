package database

import "strings"

// likeContains is a LIKE pattern matching text that contains search, used with ESCAPE '\'
func likeContains(search string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(search))
	return "%" + escaped + "%"
}
