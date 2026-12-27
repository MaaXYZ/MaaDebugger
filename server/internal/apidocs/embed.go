// Package apidocs embeds the generated OpenAPI document.
package apidocs

import _ "embed"

//go:embed openapi.json
var Spec []byte
