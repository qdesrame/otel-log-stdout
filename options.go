package otellogstdout

import (
	"time"

	"github.com/fatih/color"
	"go.opentelemetry.io/otel/log"
)

type SourceFileMode int

const (
	// Nop does nothing.
	Nop SourceFileMode = iota

	// ShortFile produces only the filename (for example main.go:69).
	ShortFile

	// LongFile produces the full file path (for example /home/user/go/src/myapp/main.go:69).
	LongFile
)

// DefaultLevelTags are the default level tags.
var DefaultLevelTags = map[log.Severity]string{
	log.SeverityDebug: color.New(color.BgCyan, color.FgHiWhite).Sprint("DEBUG"),
	log.SeverityInfo:  color.New(color.BgGreen, color.FgHiWhite).Sprint("INFO "),
	log.SeverityWarn:  color.New(color.BgYellow, color.FgHiWhite).Sprint("WARN "),
	log.SeverityError: color.New(color.BgRed, color.FgHiWhite).Sprint("ERROR"),
}

// DefaultOptions are the default options.
var DefaultOptions = Options{
	Level:         log.SeverityInfo,
	TimeFormat:    time.DateTime,
	SrcFileMode:   ShortFile,
	SrcFileLength: 0,
	MsgPrefix:     color.HiWhiteString("| "),
	MsgLength:     0,
	MsgColor:      color.New(),
	NoColor:       false,
	NoTime:        false,
	SkipAttrs:     nil,
	NoScope:       false,
	LevelTags:     DefaultLevelTags,
}

// Options represents the options passed into [NewHandler].
type (
	Options struct {
		// Level reports the minimum level to log.
		// Levels with lower levels are discarded.
		// If nil, the Handler uses [slog.LevelInfo].
		Level log.Severity

		// TimeFormat is the time format.
		TimeFormat string

		// SrcFileMode is the source file mode.
		SrcFileMode SourceFileMode

		// SrcFileLength to show fixed length filename to line up the log output, default 0 shows complete filename.
		SrcFileLength int

		// MsgPrefix to show prefix before message, default: white colored "| ".
		MsgPrefix string

		// MsgColor is the color of the message, default to empty.
		MsgColor *color.Color

		// MsgLength to show fixed length message to line up the log output, default 0 shows complete message.
		MsgLength int

		// NoColor disables color, default: false.
		NoColor bool

		// NoTime disables time, default: false.
		NoTime bool

		// SkipAttrs disables printing attributes, default: [].
		SkipAttrs []string

		// NoScope disables logger instrumentation scope, default: false.
		NoScope bool

		// LevelTags is level tag for message, default: DefaultLevelStyles
		LevelTags map[log.Severity]string
	}
	Opts func(*Options)
)

func WithLevel(l log.Severity) Opts {
	return func(o *Options) {
		o.Level = l
	}
}

func WithTimeFormat(f string) Opts {
	return func(o *Options) {
		o.TimeFormat = f
	}
}

func WithSrcFileMode(m SourceFileMode) Opts {
	return func(o *Options) {
		o.SrcFileMode = m
	}
}

func WithSrcFileLength(l int) Opts {
	return func(o *Options) {
		o.SrcFileLength = l
	}
}

func WithMsgPrefix(p string) Opts {
	return func(o *Options) {
		o.MsgPrefix = p
	}
}

func WithMsgColor(c *color.Color) Opts {
	return func(o *Options) {
		o.MsgColor = c
	}
}

func WithMsgLength(l int) Opts {
	return func(o *Options) {
		o.MsgLength = l
	}
}

func WithNoColor(n bool) Opts {
	return func(o *Options) {
		o.NoColor = n
	}
}

func WithNoTime(n bool) Opts {
	return func(o *Options) {
		o.NoTime = n
	}
}

func WithSkipAttrs(s []string) Opts {
	return func(o *Options) {
		o.SkipAttrs = s
	}
}

func WithNoScope(n bool) Opts {
	return func(o *Options) {
		o.NoScope = n
	}
}

func WithLevelTags(t map[log.Severity]string) Opts {
	return func(o *Options) {
		o.LevelTags = t
	}
}

func NewOptions(opts ...Opts) Options {
	o := DefaultOptions

	for _, opt := range opts {
		opt(&o)
	}
	/*
		tags := maps.Clone(DefaultLevelTags)
		if opts.LevelTags != nil {
			for k, v := range opts.LevelTags {
				tags[k] = v
			}
		}
		h.opts.LevelTags = tags
	*/

	return o
}
