package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/enzodevs/gobatt/internal/project"
)

func missingProject() bool {
	_, err := os.Stat("gobatt.toml")
	return errors.Is(err, fs.ErrNotExist)
}

func outsideProject() result {
	return result{Code: usage, Summary: "not a gobatt project (no gobatt.toml): run `gobatt new <dir> --module <path>` or cd into a project"}
}

func operation(ctx context.Context, args []string) result {
	var summary string
	var err error
	switch args[0] {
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
		summary, err = project.Upgrade(ctx, ".", mode)
	case "check", "doctor", "prefetch":
		if len(args) != 1 {
			return result{Code: usage, Summary: "unexpected arguments"}
		}
		if args[0] != "prefetch" && missingProject() {
			return outsideProject()
		}
		switch args[0] {
		case "check":
			err = project.CheckCommand(ctx, ".")
			summary = "Gate passed"
		case "doctor":
			summary, err = project.Doctor(ctx, ".")
		case "prefetch":
			err = project.Prefetch(ctx)
			summary = "Prefetched lockset modules, tools, schema packages and images"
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
		summary, err = project.Change(ctx, ".", name, args[0] == "add", force, drop)
	default:
		return result{Code: usage, Summary: fmt.Sprintf("unknown command %q", args[0])}
	}
	if err != nil {
		return result{Code: project.Code(err), Summary: err.Error()}
	}
	return result{Summary: summary}
}
