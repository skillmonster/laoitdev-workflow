package utils

import "strings"

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// LikeContains is the LIKE (Postgres: ILIKE) pattern for "contains s", with s taken literally: a user who
// searches for "%" or "_" gets the rows that hold that character, not every row.
func LikeContains(s string) string { return "%" + likeEscaper.Replace(s) + "%" }
