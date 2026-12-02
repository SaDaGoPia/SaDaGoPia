// Package templates embeds the README template in the binary, so the
// generator needs nothing but itself at run time.
package templates

import (
	_ "embed"
	"strings"
)

//go:embed readme.md
var readme string

// Line endings are normalised to LF so a Windows checkout (core.autocrlf)
// renders exactly what CI renders.
func lf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

func Readme() string { return lf(readme) }
