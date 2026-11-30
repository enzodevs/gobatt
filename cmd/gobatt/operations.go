package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/gobatt/gobatt/internal/project"
)

func operation(args []string) result {
	ctx := context.Background()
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
		summary, err = project.Upgrade(ctx, ".", mode)
	case "check", "doctor", "prefetch":
		if len(args) != 1 {
			return result{Code: usage, Summary: "unexpected arguments"}
		}
		switch args[0] {
		case "check":
			err = project.Check(ctx, ".")
			summary = "Gate passed"
		case "doctor":
			summary, err = project.Doctor(ctx, ".")
		case "prefetch":
			err = project.Prefetch(ctx)
			summary = "Prefetched lockset modules, tools, schema packages and images"
		}
	case "add", "remove":
		if len(args) < 2 {
			return result{Code: usage, Summary: "specify a battery"}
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
				return result{Code: usage, Summary: "specify a battery"}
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
		summary, err = project.Change(ctx, ".", name, args[0] == "add", force, drop)
	default:
		return result{Code: usage, Summary: fmt.Sprintf("unknown command %q", args[0])}
	}
	if err != nil {
		return result{Code: project.Code(err), Summary: err.Error()}
	}
	return result{Summary: summary}
}
