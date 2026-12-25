package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Head]. The options are [HeadLines] and [HeadBytes].
type Option = gloo.Option[Settings]

// HeadLines is the number of leading lines to output (-n). Default: 10.
type HeadLines int

// HeadBytes is the number of leading bytes to output, instead of lines (-c).
type HeadBytes int

// Settings is what the options of one [Head] call select.
type Settings struct {
	count   int
	isBytes bool
}

// Configure selects n leading lines.
func (n HeadLines) Configure(Settings) Settings { return Settings{count: int(n)} }

// Configure selects n leading bytes.
func (n HeadBytes) Configure(Settings) Settings { return Settings{count: int(n), isBytes: true} }
