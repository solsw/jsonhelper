package jsonhelper

import (
	"io"
)

// https://docs.openstack.org/doc-contrib-guide/json-conv.html
var (
	// Default prefix (see [json.Indent]).
	// Set once at program startup before first use, if needed.
	DefaultPrefix = ""
	// Default indent (see [json.Indent]).
	// Set once at program startup before first use, if needed.
	DefaultIndent = "    "
)

// DefaultRW calls [IndentRW] with [DefaultPrefix] and [DefaultIndent].
// It reads r to EOF and buffers the indented output before writing to w.
func DefaultRW(r io.Reader, w io.Writer) error {
	return IndentRW(r, w, DefaultPrefix, DefaultIndent)
}

// DefaultStr returns the default indented form of JSON string 'j'.
func DefaultStr(j string) (string, error) {
	return IndentStr(j, DefaultPrefix, DefaultIndent)
}

// DefaultAny returns the default indented JSON encoding of 'v' as string.
func DefaultAny(v any) (string, error) {
	return IndentAny(v, DefaultPrefix, DefaultIndent)
}
