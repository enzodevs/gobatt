package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/enzodevs/gobatt/internal/project"
)

func missingProject() bool {
	_, err := os.Stat("gobatt.toml")
	return errors.Is(err, fs.ErrNotExist)
}

func outsideProject() result {
	return result{Code: usage, Summary: "not a gobatt project (no gobatt.toml): run `gobatt new <dir> --module <path>` for a backend, `gobatt gate` for the quality gate alone, or cd into a project"}
}

// backendOnly refuses a command that changes a backend where the project has only the gate.
func backendOnly() *result {
	if gate, err := project.GateOnly("."); err == nil && gate {
		return &result{Code: usage, Summary: "this project has only the gate: `gobatt gate` refreshes it; batteries, upgrades and prefetch need a backend from `gobatt new`"}
	}
	return nil
}

func operation(ctx context.Context, args []string) result {
	var summary string
	var err error
	switch args[0] {
	case "gate":
		if len(args) != 1 {
			return result{Code: usage, Summary: "usage: gobatt gate"}
		}
		summary, err = project.InstallGate(".")
	case "upgrade":
		mode := ""
		if len(args) > 1 {
			mode = args[1]
		}
		if len(args) > 2 || (mode != "" && mode != "--continue" && mode != "--abort" && mode != "--check") {
			return result{Code: usage, Summary: "usage: gobatt upgrade [--check|--continue|--abort]"}
		}
		if missingProject() {
			return outsideProject()
		}
		if r := backendOnly(); r != nil {
			return *r
		}
		summary, err = project.Upgrade(ctx, ".", mode)
	case "prefetch":
		if !missingProject() {
			if r := backendOnly(); r != nil {
				return *r
			}
		}
		names, err := prefetchSelection(args[1:])
		if err == nil {
			err = project.Prefetch(ctx, names)
		}
		if err != nil {
			return result{Code: project.Code(err), Summary: err.Error()}
		}
		return result{Summary: "Prefetched lockset modules, tools, schema packages, images and the module graph for: " + selectionLabel(names)}
	case "check", "doctor":
		if len(args) != 1 {
			return result{Code: usage, Summary: "unexpected arguments"}
		}
		if missingProject() {
			return outsideProject()
		}
		switch args[0] {
		case "check":
			err = project.CheckCommand(ctx, ".")
			summary = "Gate passed"
		case "doctor":
			summary, err = project.Doctor(ctx, ".")
		}
	case "add", "remove":
		if len(args) < 2 {
			return result{Code: usage, Summary: "usage: gobatt " + args[0] + " <battery> — see `gobatt list`"}
		}
		f := flag.NewFlagSet(args[0], flag.ContinueOnError)
		f.SetOutput(io.Discard)
		var force, drop bool
		if args[0] == "add" {
			f.BoolVar(&force, "force-red", false, "skip the initial gate")
		} else {
			f.BoolVar(&drop, "drop-data", false, "write a down migration for review")
		}
		name := args[1]
		params := args[2:]
		if name == "--drop-data" || name == "--force-red" {
			if len(args) < 3 {
				return result{Code: usage, Summary: "usage: gobatt " + args[0] + " <battery> — see `gobatt list`"}
			}
			name = args[2]
			params = append([]string{args[1]}, args[3:]...)
		}
		if e := f.Parse(params); e != nil {
			return result{Code: usage, Summary: e.Error()}
		}
		if f.NArg() != 0 {
			return result{Code: usage, Summary: "expected one battery"}
		}
		if missingProject() {
			return outsideProject()
		}
		if r := backendOnly(); r != nil {
			return *r
		}
		summary, err = project.Change(ctx, ".", name, args[0] == "add", force, drop)
	default:
		return result{Code: usage, Summary: fmt.Sprintf("unknown command %q", args[0])}
	}
	if err != nil {
		return result{Code: project.Code(err), Summary: err.Error()}
	}
	return result{Summary: summary}
}

// prefetchSelection takes the selection flags of `new`. Without flags it uses the
// current project's batteries, or the default selection outside a project.
func prefetchSelection(args []string) ([]string, error) {
	flags := flag.NewFlagSet("prefetch", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	with := flags.String("with", "", "comma-separated batteries")
	core := flags.Bool("core-only", false, "omit default auth-password")
	if err := flags.Parse(args); err != nil {
		return nil, &project.Error{Code: usage, Err: err}
	}
	if flags.NArg() != 0 {
		return nil, &project.Error{Code: usage, Err: errors.New("usage: gobatt prefetch [--core-only] [--with ai,retrieval]")}
	}
	if len(args) == 0 && !missingProject() {
		return project.Installed(".")
	}
	return selection(*core, *with), nil
}

func selectionLabel(names []string) string {
	if len(names) == 0 {
		return "core only"
	}
	return strings.Join(names, ",")
}
