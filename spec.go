package capstone3b

import _ "embed"

// File openapi.yaml di-embed agar ikut terbawa di dalam hasil build aplikasi.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
