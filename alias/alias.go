// Package alias provides unprefixed names for the head command flags.
//
//	import "github.com/gloo-foo/cmd-head/alias"
//	head.Head(head.Lines(5))
//	head.Head(head.Bytes(20))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-head"
)

// Head re-exports the constructor.
func Head(options ...Option) gloo.Command[[]byte, []byte] { return command.Head(options...) }

// Option is one setting of [Head].
type Option = command.Option

// Lines (-n) sets the number of leading lines to emit.
type Lines = command.HeadLines

// Bytes (-c) sets the number of leading bytes to emit.
type Bytes = command.HeadBytes
