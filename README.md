# otel-log-stdout

A human-readable stdout [OpenTelemetry log](https://opentelemetry.io/docs/specs/otel/logs/) exporter for Go.

Where the upstream `stdoutlog` exporter emits JSON meant for machines, this one emits a coloured single line
per record meant for a terminal during local development:

```
2026-08-27 15:43:20 INFO  smoke/scope main.go:17 | hello there user=quentin count=42 nested[inner=v ok=true]
```

## Compatibility

The log signal of OpenTelemetry Go is still pre-1.0 and breaks between minor releases. This table records
which `go.opentelemetry.io/otel/log` each release targets. The requirement is also pinned in `go.mod`, so
Go's minimal version selection enforces it for you.

| otel-log-stdout | otel/log | otel (core) |
| --- | --- | --- |
| v0.1.0 | v0.22.0 | v1.46.0 |

## Install

```bash
go get github.com/qdesrame/otel-log-stdout
```

## Usage

Register the exporter on a `LoggerProvider` like any other:

```go
package main

import (
	"context"
	"os"

	otellogstdout "github.com/qdesrame/otel-log-stdout"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

func main() {
	exporter := otellogstdout.New(os.Stdout)

	provider := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewSimpleProcessor(exporter)),
	)
	defer provider.Shutdown(context.Background())

	// bridge it into your logging library of choice, e.g.
	// go.opentelemetry.io/contrib/bridges/otelslog
}
```

## Options

Pass options to `New`:

```go
otellogstdout.New(os.Stdout,
	otellogstdout.WithSrcFileMode(otellogstdout.LongFile),
	otellogstdout.WithMsgLength(40),
	otellogstdout.WithSkipAttrs([]string{"http.request.header.authorization"}),
)
```

| Option | Default | Effect |
| --- | --- | --- |
| `WithTimeFormat(string)` | `time.DateTime` | Layout for the leading timestamp. |
| `WithNoTime(bool)` | `false` | Drops the timestamp. |
| `WithLevelTags(map[log.Severity]string)` | `DefaultLevelTags` | Rendering of each severity tag. |
| `WithNoScope(bool)` | `false` | Drops the instrumentation scope name. |
| `WithSrcFileMode(SourceFileMode)` | `ShortFile` | `Nop`, `ShortFile` or `LongFile` for the call site. |
| `WithSrcFileLength(int)` | `0` (unpadded) | Pads/truncates the call site to line columns up. |
| `WithMsgPrefix(string)` | `"\| "` | Printed just before the body. |
| `WithMsgColor(*color.Color)` | none | Colours the body. |
| `WithMsgLength(int)` | `0` (unpadded) | Pads/truncates the body to line attributes up. |
| `WithSkipAttrs([]string)` | `nil` | Attribute keys to omit from the output. |
| `WithNoColor(bool)` | `false` | Strips every ANSI sequence from the line. |

Attributes are rendered `key=value`, cyan, with maps nested as `key[inner=v]`. Any key containing `err`
is rendered in red.

The `code.file.path`, `code.line.number` and `code.function.name` semantic-convention attributes are
consumed to build the call site rather than printed as ordinary attributes.

### Severity filtering

`WithLevel` exists but is **not currently applied** — the exporter writes every record handed to it. Filter
at the provider instead, which is where the OpenTelemetry design puts the decision, by wrapping the
processor with your own severity check.

## Development

```bash
go build ./...
go vet ./...
gofmt -l .
```
