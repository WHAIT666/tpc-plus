// Package httpapi serves the TPC+ HTTP API described in api/openapi.yaml.
//
// Types and the server interface in api.gen.go are generated from the
// contract; handlers implement StrictServerInterface, so a handler that
// does not match the spec does not compile.
package httpapi

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../../api/openapi.yaml
