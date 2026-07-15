package main

import (
	"bytes"
	"encoding/json"
)

// marshalJSON encodes v without HTML escaping, indented two spaces, with a
// trailing newline (so piped output ends cleanly).
func marshalJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

type infoQuery struct {
	Path string `json:"path"`
	Rows int    `json:"rows"`
	Cols int    `json:"cols"`
}

// infoDoc is the --json shape for `wddx info`. Pointer fields are omitted when
// nil so only the applicable root-shape count appears.
type infoDoc struct {
	File     string      `json:"file"`
	Version  string      `json:"version"`
	Root     string      `json:"root"`
	RootKeys *int        `json:"rootKeys,omitempty"`
	RootLen  *int        `json:"rootLen,omitempty"`
	RootRows *int        `json:"rootRows,omitempty"`
	RootCols *int        `json:"rootCols,omitempty"`
	Queries  []infoQuery `json:"queries"`
}

type errorDoc struct {
	Error string `json:"error"`
}

type convertResult struct {
	In     string `json:"in"`
	Out    string `json:"out,omitempty"`
	Format string `json:"format,omitempty"`
	Rows   *int   `json:"rows,omitempty"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type convertManifest struct {
	Converted int             `json:"converted"`
	Failed    int             `json:"failed"`
	Results   []convertResult `json:"results"`
}
