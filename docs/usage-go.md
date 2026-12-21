---
layout: page
title: Go library
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Go library

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go v1.26 or newer. See [Golang's install instructions](https://golang.org/doc/install) for help setting up Go. You can download the source code and we offer [tagged and released versions](https://github.com/moov-io/imagecashletter/releases/latest) as well. We highly recommend you use a tagged release for production.

```
# Add the library to your own Go module (run this inside your module's directory)
$ go get github.com/moov-io/imagecashletter@v0.18.3

# Optional: clone the repository over HTTPS to read the docs and run the examples
$ git clone https://github.com/moov-io/imagecashletter.git
$ cd imagecashletter
$ go doc github.com/moov-io/imagecashletter CashLetter
```

The package [`github.com/moov-io/imagecashletter`](https://pkg.go.dev/github.com/moov-io/imagecashletter) offers a Go-based Image Cash Letter file reader and writer. To get started, check out a specific example:

| ICL File | Read | Write |
|---------|------|-------|
| [Link](https://github.com/moov-io/imagecashletter/blob/master/examples/imagecashletter-read/iclFile.x937) | [Link](https://github.com/moov-io/imagecashletter/blob/master/examples/imagecashletter-read/main.go) | [Link](https://github.com/moov-io/imagecashletter/blob/master/examples/imagecashletter-write/main.go) |

ImageCashLetter's file handling behaviors can be modified to accommodate your specific use case. This is done by passing _options_ into ICL's `reader` and `writer` during instantiation. For example, to read EBCDIC encoded files you would instantiate a reader with `NewReader(fd, ReadVariableLineLengthOption(), ReadEbcdicEncodingOption())`.

The following options are currently supported:

| Option | Description |
|-----|-----|
| `ReadVariableLineLengthOption` | Allows Reader to split ICL files based on the Inserted Length Field. The 4-byte length prefix is big-endian (Motorola byte order), which is the Federal Reserve default. |
| `ReadLittleEndianVariableLengthOption` | Same as `ReadVariableLineLengthOption`, but the length prefix is little-endian (Intel byte order). Use this for X9.37 files produced by JHA teller systems on Windows. Do not combine it with `ReadVariableLineLengthOption`. |
| `ReadEbcdicEncodingOption` | Allows Reader to decode scanned lines from EBCDIC to UTF-8. |
| `ReadSplitFuncOption` | Sets a custom `bufio.SplitFunc` used to split the input into records. See [Custom split functions](#custom-split-functions). |
| `ReadValidateOpts` | Allows skipping validation checks for archived or non-compliant ICL files via ValidateOpts (e.g. SkipAll). Use `file.SetValidation(opts)` after read if needed for later Validate/Create calls. |
| `WriteVariableLineLengthOption` | Instructs the Writer to begin each record with a big-endian Inserted Length Field. The writer has no little-endian counterpart. |
| `WriteEbcdicEncodingOption` | Allows Writer to write file in EBCDIC. |

Run the examples from the repository root (`go run ./examples/...`); paths inside the programs are relative to the root, so `cd examples/imagecashletter-read && go run .` will fail. The write example writes to a temp file and prints the path so it does not overwrite the tracked sample.

```
$ go run ./examples/imagecashletter-read
$ go run ./examples/imagecashletter-write
```

## Custom split functions

`NewReader` splits its input into records with a [`bufio.SplitFunc`](https://pkg.go.dev/bufio#SplitFunc). The default splits on newlines, and `ReadVariableLineLengthOption` and `ReadLittleEndianVariableLengthOption` split on a 4-byte length prefix. For a vendor-specific framing, write your own `bufio.SplitFunc` and pass it with `ReadSplitFuncOption`. Do not combine it with the other split options, as the last one applied wins. A nil split function is ignored and the splitter already configured stays in place.

The Reader calls your function repeatedly with the bytes buffered so far (`data`) and whether the input has ended (`atEOF`). It returns:

| Return value | Meaning |
|-----|-----|
| `advance` | How many bytes to consume from `data` before the next call. |
| `token` | The record to hand to the parser. The Reader does not keep `token` after the call, so you do not need to copy it. Return `nil` to ask for more data. |
| `err` | A non-nil error stops the read and is reported in the error returned by `Reader.Read`. |

Follow these rules:

- When `data` does not yet hold a whole record and `atEOF` is false, return `0, nil, nil` so the Reader reads more bytes.
- When `atEOF` is true and `data` is empty, return `0, nil, nil` to finish cleanly.
- When `atEOF` is true and `data` holds an incomplete record, return an error such as `io.ErrUnexpectedEOF`. Returning `0, nil, nil` here stops the scan without an error and silently drops the trailing bytes, so a truncated file is accepted.
- To stop early, or to deliver a last record, return `bufio.ErrFinalToken`. It stops the scan successfully and `Reader.Read` does not return it. A non-nil `token` returned with it is still passed to the parser as the final record.
- At EOF, do not keep returning a non-nil `token` with `advance` set to 0, because the scanner panics after 100 such calls.
- A record can be at most 64 kB unless you raise the limit with `BufferSizeOption`.

For example, some vendors write a 4-byte big-endian length that counts the length field itself, while `ReadVariableLineLengthOption` expects a length that excludes it:

```go
package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"github.com/moov-io/imagecashletter"
)

func scanLengthIncludingPrefix(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if len(data) < 4 {
		if atEOF {
			return 0, nil, io.ErrUnexpectedEOF
		}
		return 0, nil, nil
	}
	n := int(binary.BigEndian.Uint32(data[:4]))
	if n < 4 {
		return 0, nil, fmt.Errorf("invalid record length %d", n)
	}
	if n > len(data) {
		if atEOF {
			return 0, nil, io.ErrUnexpectedEOF
		}
		return 0, nil, nil
	}
	return n, data[4:n], nil
}

func main() {
	fd, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer fd.Close()

	r := imagecashletter.NewReader(fd, imagecashletter.ReadSplitFuncOption(scanLengthIncludingPrefix))
	file, err := r.Read()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(file.CashLetters), "cash letters")
}
```

## Command-line tools

`cmd/readImageCashLetter` prints summary counts (or JSON with `-json`) from an ICL file. The default sample at `cmd/readImageCashLetter/BNK20181015-A.icl` is fixed-width ASCII and can be read with no extra flags. Most files under `test/testdata/` use 4-byte inserted-length prefixes and need `-variable-length`; EBCDIC files also need `-ebcdic`. Without those flags, variable-length or EBCDIC files fail with `recordType is an unknown record type`.

```
# Fixed-width ASCII (the default sample in that directory)
$ go run ./cmd/readImageCashLetter -fPath=cmd/readImageCashLetter/BNK20181015-A.icl

# Variable-length ASCII
$ go run ./cmd/readImageCashLetter -variable-length -fPath=test/testdata/valid-ascii.x937

# Variable-length EBCDIC
$ go run ./cmd/readImageCashLetter -variable-length -ebcdic -fPath=test/testdata/valid-ebcdic.x937
```
