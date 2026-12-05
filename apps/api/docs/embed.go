package docs

import _ "embed"

// OpenAPISpec holds the embedded OpenAPI 3.1 YAML specification.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
