// Command gobatt installs and maintains copy-in Go backend batteries.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/gobatt/gobatt/internal/catalog"
)

const (
	ok        = 0
	failed    = 1
	usage     = 2
	findings  = 3
	conflicts = 4
)

type result struct {
	Code      int               `json:"code"`
	Summary   string            `json:"summary"`
	Batteries []catalog.Battery `json:"batteries,omitempty"`
}

func execute(ctx context.Context, args []string) result {
	if len(args) == 0 {
		return result{Code: usage, Summary: "usage: gobatt <command> [--json]"}
	}
	switch args[0] {
	case "add", "remove", "doctor", "check", "prefetch", "upgrade":
		return operation(ctx, args)
	}
	if args[0] == "list" {
		return browse(args[1:])
	}
	if args[0] == "new" {
		return newProject(ctx, args[1:])
	}
	if len(args) > 1 {
		return result{Code: usage, Summary: "unexpected arguments"}
	}
	switch args[0] {
	case "--help", "help", "-h":
		return result{Summary: "gobatt commands: new, add, remove, list, doctor, check, prefetch, upgrade, version"}
	case "version", "--version":
		return result{Summary: "gobatt " + catalog.Version + " · lockset " + catalog.Current}
	default:
		return result{Code: usage, Summary: "unknown command: " + args[0]}
	}
}

func run(ctx context.Context, args []string, out io.Writer) int {
	var inputs []string
	structured := false
	for _, arg := range args {
		if arg == "--json" {
			structured = true
		} else {
			inputs = append(inputs, arg)
		}
	}
	r := execute(ctx, inputs)
	var err error
	if structured {
		err = json.NewEncoder(out).Encode(r)
	} else {
		_, err = fmt.Fprintln(out, r.Summary)
	}
	if err != nil {
		return failed
	}
	return r.Code
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout)
	stop()
	os.Exit(code) //nolint:forbidigo // The CLI exposes command status to the calling process.
}
