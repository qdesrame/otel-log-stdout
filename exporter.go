package otellogstdout

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/fatih/color"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/log"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

var _ log.Exporter = &Exporter{}

type Exporter struct {
	attrs []attribute.KeyValue
	opts  Options
	mu    *sync.Mutex
	out   io.Writer
}

func New(out io.Writer, opts ...Opts) *Exporter {
	h := &Exporter{
		out:  out,
		mu:   &sync.Mutex{},
		opts: NewOptions(opts...),
	}
	return h
}

func (e *Exporter) clone() *Exporter {
	return &Exporter{
		attrs: e.attrs,
		opts:  e.opts,
		mu:    e.mu,
		out:   e.out,
	}
}

// WithAttrs implements slog.Handler.WithAttrs .
func (e *Exporter) WithAttrs(attrs []attribute.KeyValue) *Exporter {
	h2 := e.clone()
	h2.attrs = append(h2.attrs, attrs...)
	return h2
}

func (e *Exporter) exportLogRecord(r log.Record) error {
	bf := getBuffer()
	bf.Reset()

	if !e.opts.NoTime && !r.Timestamp().IsZero() {

		color.New(color.Faint).Fprint(bf, r.Timestamp().Format(e.opts.TimeFormat))
		fmt.Fprint(bf, " ")
	}

	fmt.Fprint(bf, e.opts.LevelTags[r.Severity()])

	if !e.opts.NoScope && r.InstrumentationScope().Name != "" {
		fmt.Fprint(bf, " ")
		fmt.Fprint(bf, color.New(color.FgBlue).Sprint(r.InstrumentationScope().Name))
	}

	if r.TraceID().IsValid() {
		fmt.Fprint(bf, " ")
		fmt.Fprint(bf, color.New(color.FgMagenta).Sprint(r.TraceID().String()))
	}

	if r.SpanID().IsValid() {
		fmt.Fprint(bf, " ")
		fmt.Fprint(bf, color.New(color.FgBlue).Sprint(r.SpanID().String()))
	}

	fmt.Fprint(bf, " ")

	var source Source

	// we need the attributes here, as we can print a longer string if there are no attributes
	var attrs []attribute.KeyValue
	attrs = append(attrs, e.attrs...)
	r.WalkAttributes(func(a attribute.KeyValue) bool {
		switch a.Key {
		case semconv.CodeFilePathKey:
			source.File = a.Value.AsString()
		case semconv.CodeLineNumberKey:
			source.Line = int(a.Value.AsInt64())
		case semconv.CodeFunctionNameKey:
			source.Function = a.Value.AsString()
		default:
			if !slices.Contains(e.opts.SkipAttrs, string(a.Key)) {
				attrs = append(attrs, a)
			}
		}
		return true
	})

	e.printSource(bf, source)

	fmt.Fprint(bf, e.opts.MsgPrefix)
	formattedMessage := r.Body().AsString()
	if e.opts.MsgLength > 0 && len(attrs) > 0 {
		if len(formattedMessage) > e.opts.MsgLength {
			formattedMessage = formattedMessage[:e.opts.MsgLength-1] + "…" // Truncate and add ellipsis if too long
		} else {
			// Pad with spaces if too short
			lenStr := strconv.Itoa(e.opts.MsgLength)
			formattedMessage = fmt.Sprintf("%-"+lenStr+"s", formattedMessage)
		}
	}
	if e.opts.MsgColor == nil {
		e.opts.MsgColor = color.New() // set to empty otherwise we have a null pointer
	}
	fmt.Fprintf(bf, "%s", e.opts.MsgColor.Sprint(formattedMessage))

	e.printAttrs(bf, "", attrs)

	fmt.Fprint(bf, "\n")

	if e.opts.NoColor {
		stripANSI(bf)
	}

	e.mu.Lock()
	_, err := io.Copy(e.out, bf)
	e.mu.Unlock()

	freeBuffer(bf)

	return err
}

func (e *Exporter) printSource(bf *bytes.Buffer, source Source) {
	if source.IsZero() {
		return
	}
	var filename string
	switch e.opts.SrcFileMode {
	case Nop:
		break
	case ShortFile:
		filename = filepath.Base(source.File)
	case LongFile:
		filename = source.File
	}
	lineStr := fmt.Sprintf(":%d", source.Line)
	formatted := fmt.Sprintf("%s ", filename+lineStr)
	if e.opts.SrcFileLength > 0 {
		maxFilenameLen := e.opts.SrcFileLength - len(lineStr) - 1
		if len(filename) > maxFilenameLen {
			filename = filename[:maxFilenameLen] // Truncate if too long
		}
		lenStr := strconv.Itoa(e.opts.SrcFileLength)
		formatted = fmt.Sprintf("%-"+lenStr+"s", filename+lineStr)
	}
	fmt.Fprint(bf, formatted)
}

func (e *Exporter) printAttrs(bf *bytes.Buffer, prefix string, attrs []attribute.KeyValue) {
	if prefix != "" {
		prefix = prefix + "["
		fmt.Fprint(bf, color.New(color.FgCyan).Sprint(prefix))
	}
	for i, a := range attrs {
		if i != 0 || prefix == "" {
			fmt.Fprint(bf, " ")
		}
		//for i, g := range e.groups {
		//	fmt.Fprint(bf, color.New(color.FgCyan).Sprint(g))
		//	if i != len(e.groups) {
		//		fmt.Fprint(bf, color.New(color.FgCyan).Sprint("."))
		//	}
		//}

		if strings.Contains(string(a.Key), "err") {
			fmt.Fprint(bf, color.New(color.FgRed).Sprintf("%s=", a.Key)+a.Value.String())
		} else {
			switch a.Value.Type() {
			case attribute.MAP:
				e.printAttrs(bf, prefix+string(a.Key), a.Value.AsMap())
			default:
				fmt.Fprint(bf, color.New(color.FgCyan).Sprintf("%s=", a.Key)+a.Value.String())
			}
		}
	}
	if prefix != "" {
		fmt.Fprint(bf, color.New(color.FgCyan).Sprint("]"))
	}
}

func (e *Exporter) Export(ctx context.Context, records []log.Record) error {
	for _, record := range records {
		err := e.exportLogRecord(record)
		if err != nil {
			return err
		}
	}
	return nil
}

func (e *Exporter) Shutdown(ctx context.Context) error {
	return nil
}

func (e *Exporter) ForceFlush(ctx context.Context) error {
	return nil
}
