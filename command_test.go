package command_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-head"
)

const errUpstream gloo.Error = "upstream failed"

// twelve is an input that is longer than the default of 10 lines.
var twelve = strings.Split("a b c d e f g h i j k l", " ")

// head runs the command over lines, and returns its output lines and its error.
func head(t *testing.T, input gloo.Stream[[]byte], options ...command.Option) ([]string, error) {
	t.Helper()
	var lines []string
	for item := range command.Head(options...).Execute(t.Context(), input).Chan() {
		if item.Error != nil {
			return lines, item.Error
		}
		lines = append(lines, string(item.Value))
	}
	return lines, nil
}

func stream(lines ...string) gloo.Stream[[]byte] {
	items := make([][]byte, len(lines))
	for i, line := range lines {
		items[i] = []byte(line)
	}
	return gloo.StreamOf(items...)
}

func TestHead(t *testing.T) {
	short := []string{"ab", "", "cde"}
	for _, tt := range []struct {
		wantErr error
		name    string
		options []command.Option
		input   []string
		want    []string
	}{
		{name: "H1 the first lines", options: []command.Option{command.HeadLines(2)}, input: short, want: short[:2]},
		{name: "H1 each line", options: []command.Option{command.HeadLines(3)}, input: short, want: short},
		{name: "H1 a shorter input", options: []command.Option{command.HeadLines(9)}, input: short, want: short},
		{name: "H1 no input", options: []command.Option{command.HeadLines(9)}},
		{name: "H2 a part of a line", options: []command.Option{command.HeadBytes(1)}, input: short, want: []string{"a"}},
		{name: "H2 a line without its newline", options: []command.Option{command.HeadBytes(2)}, input: short, want: []string{"ab"}},
		{name: "H2 a line with its newline", options: []command.Option{command.HeadBytes(3)}, input: short, want: []string{"ab"}},
		{name: "H2 an empty line", options: []command.Option{command.HeadBytes(4)}, input: short, want: []string{"ab", ""}},
		{name: "H2 two lines and a part", options: []command.Option{command.HeadBytes(6)}, input: short, want: []string{"ab", "", "cd"}},
		{name: "H2 a shorter input", options: []command.Option{command.HeadBytes(99)}, input: short, want: short},
		{name: "H2 no input", options: []command.Option{command.HeadBytes(1)}},
		{name: "H3 the default", input: twelve, want: twelve[:10]},
		{
			name: "H3 the last option is lines", options: []command.Option{command.HeadBytes(1), command.HeadLines(2)},
			input: short, want: short[:2],
		},
		{
			name: "H3 the last option is bytes", options: []command.Option{command.HeadLines(2), command.HeadBytes(1)},
			input: short, want: []string{"a"},
		},
		{name: "H4 zero lines", options: []command.Option{command.HeadLines(0)}, input: short},
		{name: "H4 zero bytes", options: []command.Option{command.HeadBytes(0)}, input: short},
		{name: "H4 negative lines", options: []command.Option{command.HeadLines(-1)}, input: short, wantErr: command.ErrNegativeCount},
		{name: "H4 negative bytes", options: []command.Option{command.HeadBytes(-1)}, input: short, wantErr: command.ErrNegativeCount},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := head(t, stream(tt.input...), tt.options...)
			if !slices.Equal(got, tt.want) || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// H5: the input sends 3 lines, then waits until it is stopped.
func TestHeadEndsWhenItsOutputIsComplete(t *testing.T) {
	for name, option := range map[string]command.Option{
		"lines":      command.HeadLines(3),
		"bytes":      command.HeadBytes(5),
		"zero lines": command.HeadLines(0),
		"zero bytes": command.HeadBytes(0),
	} {
		t.Run(name, func(t *testing.T) {
			hasStopped := false
			silent := gloo.Generate(t.Context(), func(ctx context.Context, send func([]byte) bool, _ func(error)) {
				for range 3 {
					send([]byte("x"))
				}
				<-ctx.Done()
				hasStopped = true
			})
			if _, err := head(t, silent, option); err != nil || !hasStopped {
				t.Errorf("err = %v, input stopped = %v", err, hasStopped)
			}
		})
	}
}

func TestHeadReportsAnErrorOfItsInput(t *testing.T) {
	for name, option := range map[string]command.Option{"lines": command.HeadLines(2), "bytes": command.HeadBytes(9)} {
		t.Run(name, func(t *testing.T) {
			failing := gloo.Generate(t.Context(), func(_ context.Context, send func([]byte) bool, sendErr func(error)) {
				send([]byte("a"))
				sendErr(errUpstream)
			})
			got, err := head(t, failing, option)
			if !slices.Equal(got, []string{"a"}) || !errors.Is(err, errUpstream) {
				t.Errorf("got %q, %v; want [a], %v", got, err, errUpstream)
			}
		})
	}
}

// FuzzHeadBytes compares H2 with its definition: a prefix of the whole text.
func FuzzHeadBytes(f *testing.F) {
	f.Add("ab\n\ncde", 4)
	f.Add("", 1)
	f.Add("\n\n", 2)
	f.Fuzz(func(t *testing.T, text string, n int) {
		n = max(n, 1)
		lines := strings.Split(text, "\n")
		whole := text + "\n"
		want := strings.TrimSuffix(whole[:min(n, len(whole))], "\n")
		got, err := head(t, stream(lines...), command.HeadBytes(n))
		if err != nil || strings.Join(got, "\n") != want {
			t.Errorf("first %d bytes of %q = %q, %v; want %q", n, whole, got, err, want)
		}
	})
}
