package main

import (
	"bufio"
	"io"
	"os"
)

// DefaultBytesPerToken is the assumed number of bytes in one token for a run
// of word characters. Four is the usual rule of thumb for English text.
const DefaultBytesPerToken = 4

// maxLineBytes caps a single scanned line. Pretty printed webhook payloads can
// land on one very long line, so the scanner buffer is raised well above the
// 64 KiB default.
const maxLineBytes = 8 << 20

// Result holds the counts for one file.
type Result struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	Lines  int    `json:"lines"`
	Tokens int    `json:"tokens"`
}

// Counter estimates tokens from raw bytes. The zero value is usable and falls
// back to DefaultBytesPerToken.
type Counter struct {
	BytesPerToken int
}

// NewCounter returns a Counter, using the default when n is not positive.
func NewCounter(n int) Counter {
	if n <= 0 {
		n = DefaultBytesPerToken
	}
	return Counter{BytesPerToken: n}
}

// wordByte reports whether b belongs to a word run.
func wordByte(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z':
		return true
	case b >= 'A' && b <= 'Z':
		return true
	case b >= '0' && b <= '9':
		return true
	}
	return b == '_'
}

// CountLine estimates the tokens in one line. Whitespace ends the current run,
// word bytes extend it, any other ASCII byte costs one token, and bytes above
// 0x7f add three to the run so CJK text is not undercounted.
func (c Counter) CountLine(line []byte) int {
	per := c.BytesPerToken
	if per <= 0 {
		per = DefaultBytesPerToken
	}
	tokens := 0
	run := 0
	flush := func() {
		if run > 0 {
			tokens += (run + per - 1) / per
			run = 0
		}
	}
	for _, b := range line {
		switch {
		case b == ' ' || b == '\t' || b == '\r' || b == '\n':
			flush()
		case wordByte(b):
			run++
		case b >= 0x80:
			run += 3
		default:
			flush()
			tokens++
		}
	}
	flush()
	return tokens
}

// countingReader remembers how many bytes were read.
type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// CountReader scans r line by line and returns the counts for it.
func (c Counter) CountReader(path string, r io.Reader) (Result, error) {
	cr := &countingReader{r: r}
	scanner := bufio.NewScanner(cr)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)

	res := Result{Path: path}
	for scanner.Scan() {
		res.Lines++
		res.Tokens += c.CountLine(scanner.Bytes())
	}
	if err := scanner.Err(); err != nil {
		return Result{}, err
	}
	res.Bytes = cr.n
	return res, nil
}

// CountFile opens path and counts it.
func (c Counter) CountFile(path string) (Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return Result{}, err
	}
	defer f.Close()
	return c.CountReader(path, f)
}
