# jsonhelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/jsonhelper.svg)](https://pkg.go.dev/github.com/solsw/jsonhelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/jsonhelper)

Helpers for Go's [encoding/json](https://pkg.go.dev/encoding/json) package.

## Installation

```sh
go get github.com/solsw/jsonhelper
```

```go
import "github.com/solsw/jsonhelper"
```

## Overview

The package provides convenience wrappers around [`json.Indent`](https://pkg.go.dev/encoding/json#Indent)
and [`json.MarshalIndent`](https://pkg.go.dev/encoding/json#MarshalIndent) that operate on
[`io.Reader`]/[`io.Writer`], strings, and arbitrary values, plus a set of `Default*` variants
that apply a package-wide default `prefix` and `indent`.

For the meaning of the `prefix` and `indent` arguments, see the
[`json.Indent`](https://pkg.go.dev/encoding/json#Indent) documentation.

## Indent functions

These take explicit `prefix` and `indent` arguments.

| Function | Description |
| --- | --- |
| `IndentRW(r io.Reader, w io.Writer, prefix, indent string) error` | Reads JSON from `r` and writes indented JSON to `w`. |
| `IndentStr(j, prefix, indent string) (string, error)` | Returns the indented form of JSON string `j`. |
| `IndentAny(v any, prefix, indent string) (string, error)` | Returns the indented JSON encoding of `v` as a string. |

## Default functions

These use the package variables `DefaultPrefix` and `DefaultIndent`.

| Variable | Default value |
| --- | --- |
| `DefaultPrefix` | `""` |
| `DefaultIndent` | `"    "` (four spaces) |

Set them once at program startup, before first use, if you need different values.

| Function | Description |
| --- | --- |
| `DefaultRW(r io.Reader, w io.Writer) error` | Like `IndentRW` using the default prefix and indent. |
| `DefaultStr(j string) (string, error)` | Like `IndentStr` using the default prefix and indent. |
| `DefaultAny(v any) (string, error)` | Like `IndentAny` using the default prefix and indent. |

## Reader and writer behavior

`IndentRW` and `DefaultRW` expect one JSON value. They read to EOF and buffer
both the input and the formatted output in memory. When supplying input through
a pipe, close its writing end after the value so formatting can finish.

If reading fails or the input is invalid JSON, the function returns the error
before writing anything. If the writer returns an error, the function returns
that error and the destination may already contain part of the formatted JSON.

## Examples

Indent a JSON string:

```go
out, err := jsonhelper.IndentStr(`{"name":"Go","year":2009}`, "", "  ")
if err != nil {
    log.Fatal(err)
}
fmt.Println(out)
// {
//   "name": "Go",
//   "year": 2009
// }
```

Indent an arbitrary value:

```go
v := map[string]any{"name": "Go", "year": 2009}
out, err := jsonhelper.DefaultAny(v)
if err != nil {
    log.Fatal(err)
}
fmt.Println(out)
```

Indent JSON from standard input and write it to standard output.

```go
if err := jsonhelper.DefaultRW(os.Stdin, os.Stdout); err != nil {
    log.Fatal(err)
}
```

[`io.Reader`]: https://pkg.go.dev/io#Reader
[`io.Writer`]: https://pkg.go.dev/io#Writer
