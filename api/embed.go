package api

import "embed"

//go:embed openapi.yaml openapi.json
var Specs embed.FS
