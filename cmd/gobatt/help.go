package main

const commits = `
It commits the result itself, as gobatt <gobatt@localhost>. It works in a
separate worktree and starts only from a clean tree (staged, unstaged and
untracked files all count), so the commit never contains your own changes.
If anything fails, your branch is untouched. Undo with git revert.`

// help says what a command changes, above all what it commits.
var help = map[string]string{
	"new": `usage: gobatt new <target> --module <path> [--core-only] [--with ai,retrieval] [--embedding-dimensions 3072]
Creates a project in a new or empty directory, runs its gate and makes the first commit.`,
	"gate": `usage: gobatt gate
Installs the quality gate alone at the root of any Go module, or refreshes it
to this release: the lint config, the gate scripts, gobatt.toml and a note in
AGENTS.md. No backend, database or battery. It refuses to replace a
.golangci.yml or script of yours, and commits nothing: run gobatt check, fix
what it names, then commit.`,
	"add": `usage: gobatt add <battery> [--force-red]
Installs a battery and the ones it requires, then runs the gate. --force-red
skips the gate run before the change.
` + commits,
	"remove": `usage: gobatt remove <battery> [--drop-data]
Removes a battery's code, then runs the gate. Migrations and data stay;
--drop-data also writes a down migration for you to review.
` + commits,
	"upgrade": `usage: gobatt upgrade [--check|--continue|--abort]
Merges this gobatt release into the project and runs the gate. --check only
prints what would change.
` + commits + `
The exception is an upgrade you have to finish: after a conflict, or a release
that breaks product code, the merged project is left in your working copy.
--continue then commits it with every change you made to tracked files since,
plus new files you added with git add; it refuses other untracked files.
--abort restores the release files and keeps your edits.`,
	"list":     "usage: gobatt list\nLists the catalog with each battery's kind, status and requirements.",
	"show":     "usage: gobatt show <battery>\nPrints a battery's pins, files, recipes and curation record.",
	"check":    "usage: gobatt check\nVerifies the gate's own files, then runs the gate. Changes nothing.",
	"doctor":   "usage: gobatt doctor\nReports compatibility, local modifications, dependency drift and vulnerabilities. Changes nothing.",
	"prefetch": "usage: gobatt prefetch [--core-only] [--with ai,retrieval]\nWarms the caches GOBATT_OFFLINE=1 needs; by default for the current project's batteries.",
	"version":  "usage: gobatt version\nPrints the binary version and its lockset.",
}
