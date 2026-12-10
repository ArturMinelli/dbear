// Package skills embeds the agent skill so the binary can install it.
package skills

import _ "embed"

//go:embed dbear/SKILL.md
var DBear string
