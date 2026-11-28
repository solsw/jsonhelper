package jsonhelper

import (
	"bytes"
	"encoding/json"
	"io"
)

// IndentRW reads a JSON value from r and writes its indented form to w.
// It reads to EOF and buffers both the input and the indented output before writing to w.
// (See [json.Indent] for 'prefix' and 'indent' usage.)
func IndentRW(r io.Reader, w io.Writer, prefix, indent string) error {
	bb, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	var dst bytes.Buffer
	if err := json.Indent(&dst, bb, prefix, indent); err != nil {
		return err
	}
	_, err = dst.WriteTo(w)
	return err
}

// IndentStr returns the indented form of JSON string 'j'.
// (See [json.Indent] for 'prefix' and 'indent' usage.)
func IndentStr(j, prefix, indent string) (string, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(j), prefix, indent); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// IndentAny returns the indented JSON encoding of 'v' as string.
// (See [json.Indent] for 'prefix' and 'indent' usage.)
func IndentAny(v any, prefix, indent string) (string, error) {
	bb, err := json.MarshalIndent(v, prefix, indent)
	if err != nil {
		return "", err
	}
	return string(bb), nil
}
