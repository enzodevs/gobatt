package main

import (
	"context"
	"flag"
	"io"
	"strings"

	"github.com/enzodevs/gobatt/internal/catalog"
	"github.com/enzodevs/gobatt/internal/project"
)

func newProject(ctx context.Context, args []string) result {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return result{Code: usage, Summary: "usage: gobatt new <target> --module <path> [--core-only] [--with ai,retrieval]"}
	}
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	mod := flags.String("module", "", "Go module path")
	with := flags.String("with", "", "comma-separated batteries")
	width := flags.Int("embedding-dimensions", catalog.DefaultVectorWidth, "installed vector width (1–4000)")
	core := flags.Bool("core-only", false, "omit default auth-password")
	if err := flags.Parse(args[1:]); err != nil {
		return result{Code: usage, Summary: err.Error()}
	}
	if flags.NArg() != 0 || *mod == "" {
		return result{Code: usage, Summary: "new requires --module and accepts one target"}
	}
	head, err := project.NewWithWidth(ctx, args[0], *mod, selection(*core, *with), *width)
	if err != nil {
		return result{Code: project.Code(err), Summary: err.Error()}
	}
	return result{Summary: "Gate passed · first commit " + head + "\nReady: cd " + args[0] + " && scripts/dev.sh"}
}

// selection turns the --core-only and --with flags into battery names.
func selection(core bool, with string) []string {
	var names []string
	if !core {
		names = append(names, "auth-password")
	}
	if with != "" {
		names = append(names, strings.Split(with, ",")...)
	}
	return names
}
