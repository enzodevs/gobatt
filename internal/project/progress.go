package project

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type outputKey struct{}

// Output keeps command diagnostics separate from the CLI's machine-readable result.
type Output struct {
	progress io.Writer
	log      *os.File
	gate     string
	err      error
}

func WithOutput(ctx context.Context, w io.Writer) (context.Context, *Output) {
	o := &Output{progress: w}
	return context.WithValue(ctx, outputKey{}, o), o
}

func phase(ctx context.Context, name string) {
	if o, ok := ctx.Value(outputKey{}).(*Output); ok && o != nil && o.err == nil {
		_, o.err = fmt.Fprintln(o.progress, name)
	}
}

func record(ctx context.Context, name string, args []string, data []byte) error {
	o, ok := ctx.Value(outputKey{}).(*Output)
	if !ok || o == nil {
		return nil
	}
	if o.err != nil {
		return o.err
	}
	if o.log == nil {
		f, err := os.CreateTemp("", "gobatt-command-*.log")
		if err != nil {
			return err
		}
		o.log = f
	}
	_, err := fmt.Fprintf(o.log, "$ %s %s\n%s\n", name, strings.Join(args, " "), data)
	if name == "scripts/check.sh" {
		o.gate = strings.TrimSpace(string(data))
	}
	return err
}

func (o *Output) Finish(success bool) (string, error) {
	if o.log == nil {
		return "", o.err
	}
	name := o.log.Name()
	err := errors.Join(o.err, o.log.Close())
	if success {
		return "", errors.Join(err, os.Remove(name))
	}
	return name, err
}

func (o *Output) GateReport() string { return o.gate }
