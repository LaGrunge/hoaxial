// Package balance embeds the card set checked by check.py.
package balance

import _ "embed"

//go:embed cards.json
var Cards []byte
