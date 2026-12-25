// Package command provides head, which outputs the first part of its input.
package command

import (
	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// ErrNegativeCount is the error of a run whose count is below zero.
const ErrNegativeCount gloo.Error = "head: the count is negative"

// defaultLines is the number of lines without an option.
const defaultLines = 10

// Head outputs the first part of its input.
//
//   - H1: HeadLines(n) outputs the first n lines, or each line of a shorter input.
//   - H2: HeadBytes(n) outputs the first n bytes, where each line counts its
//     newline. The last line can be a part of an input line.
//   - H3: Without an option, the output is the first 10 lines. With several
//     options, the last one applies.
//   - H4: A count of 0 outputs nothing. A negative count fails with
//     ErrNegativeCount.
//   - H5: The run ends as soon as the output is complete, and stops its input.
//   - H6: An error of the input ends the output after the lines before it.
func Head(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{count: defaultLines}, options...)
	switch {
	case s.count < 0:
		return patterns.Fail[[]byte](ErrNegativeCount.With(nil, "count", s.count))
	case s.isBytes && s.count > 0:
		return leadingBytes(byteCount(s.count))
	default:
		return patterns.Head[[]byte](patterns.Count(s.count))
	}
}

// byteCount is a number of bytes, with a newline for each line.
type byteCount int

// leadingBytes outputs lines until n bytes are complete, and cuts the last one.
func leadingBytes(n byteCount) gloo.Command[[]byte, []byte] {
	return patterns.Until(func() func([]byte) ([][]byte, error) {
		remaining := int(n)
		return func(line []byte) ([][]byte, error) {
			if remaining <= len(line)+1 {
				return [][]byte{line[:min(remaining, len(line))]}, patterns.ErrDone
			}
			remaining -= len(line) + 1
			return [][]byte{line}, nil
		}
	})
}
