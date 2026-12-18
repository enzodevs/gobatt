// Command gobatt installs and maintains copy-in Go backend batteries.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/enzodevs/gobatt/internal/catalog"
	"github.com/enzodevs/gobatt/internal/project"
)

const (
	ok        = 0
	failed    = 1
	usage     = 2
	findings  = 3
	conflicts = 4
)

type result struct {
	Code      int       `json:"code"`
	Summary   string    `json:"summary,omitempty"`
	Battery   *detail   `json:"battery,omitempty"`
	Batteries []listing `json:"batteries,omitempty"`
}

func execute(ctx context.Context, args []string) result {
	if len(args) == 0 {
		return result{Code: usage, Summary: "usage: gobatt <command> [--json]"}
	}
	if len(args) > 1 && slices.ContainsFunc(args[1:], func(a string) bool { return a == "--help" || a == "-h" }) {
		if text, ok := help[args[0]]; ok {
			return result{Summary: text}
		}
	}
	switch args[0] {
	case "add", "remove", "doctor", "check", "prefetch", "upgrade", "gate":
		return operation(ctx, args)
	}
	if args[0] == "show" {
		if len(args) != 2 {
			return result{Code: usage, Summary: "usage: `gobatt show <battery>` — see `gobatt list`"}
		}
		return browse(args[1:])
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
		return result{Summary: "gobatt commands: new, gate, add, remove, list, show, doctor, check, prefetch, upgrade, version\nRun gobatt <command> --help for what a command changes. new, add, remove and upgrade commit their result."}
	case "version", "--version":
		return result{Summary: "gobatt " + catalog.Version + " · lockset " + catalog.Current}
	default:
		return result{Code: usage, Summary: "unknown command: " + args[0]}
	}
}

func run(ctx context.Context, args []string, out, diagnostics io.Writer) int {
	var inputs []string
	structured := false
	for _, arg := range args {
		if arg == "--json" {
			structured = true
		} else {
			inputs = append(inputs, arg)
		}
	}
	ctx, output := project.WithOutput(ctx, diagnostics)
	r := execute(ctx, inputs)
	log, logErr := output.Finish(r.Code == ok)
	if logErr != nil {
		r = result{Code: failed, Summary: logErr.Error()}
	}
	gate := output.GateReport()
	if r.Code == ok && len(inputs) == 1 && inputs[0] == "check" && gate != "" {
		r.Summary = gate
	}

	if r.Code != ok {
		cmd := ""
		if len(inputs) > 0 {
			cmd = inputs[0]
		}
		fix := "see `gobatt help`"
		switch cmd {
		case "add", "remove", "show", "list":
			fix = "see `gobatt list`"
		case "new":
			fix = "run `gobatt new <dir> --module <path>`"
		case "gate":
			fix = "see `gobatt gate --help`"
		case "check", "doctor":
			fix = "review the findings and run `gobatt doctor`"
		case "upgrade":
			fix = "run `gobatt upgrade --check`"
		case "prefetch":
			fix = "check connectivity and run `gobatt prefetch`"
			if r.Code == usage {
				fix = "see `gobatt list` for battery names"
			}
		}
		if r.Code == conflicts {
			fix = "resolve and run `gobatt upgrade --continue`, or run `gobatt upgrade --abort`"
		}
		if r.Code == findings && strings.Contains(gate, "check: fail (") {
			r.Summary = fix + "\n" + gate
			if log != "" {
				r.Summary = fix + " — command log: " + log + "\n" + gate
			}
		} else {
			if log != "" {
				line, _, _ := strings.Cut(r.Summary, "\n")
				r.Summary = line + " — log: " + log
			}
			r.Summary = strings.Join(strings.Fields(r.Summary), " ")
			if !strings.Contains(r.Summary, "`gobatt ") {
				r.Summary = strings.TrimSpace(r.Summary) + " — " + fix
			}
		}
		if !structured {
			out = diagnostics
		}
	}
	var err error
	if structured {
		if r.Batteries != nil || r.Battery != nil {
			r.Summary = ""
		}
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
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code) //nolint:forbidigo // The CLI exposes command status to the calling process.
}
