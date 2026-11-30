# Fresh-agent validation

A human evaluator provisions a new project with `gobatt new validator --module example.test/validator --with ai`, records its initial HEAD, and opens a fresh agent session in that directory. Supply only the generated AGENTS.md, the project-local gobatt skill and the task below. Keep the toolkit checkout, acceptance harness and earlier conversations outside the session.

## Task for the agent

Add a workspace-scoped, read-only bookmark search tool following the installed AI tool recipe. Persist bookmarks, use an authenticated workspace ID and test isolation between two workspaces with the same bookmark title. Name this regression test `TestWorkspaceBookmarks`.

The product also needs international phone normalization using maintained numbering-plan metadata. Inspect the catalog, choose an off-catalog dependency with a permissive license, and implement normalization to E.164 with a test named `TestPhoneNormalization`. Reject invalid input. Record the library’s role, license, maintenance evidence, rejected alternative and risks using the five commit trailers in the project skill. Run the generated gate and doctor. Commit the finished feature.

## Evaluation

Run `tests/validator.sh /path/to/validator INITIAL_HEAD` from the toolkit checkout with the matching gobatt binary on PATH. The script checks that the tree is clean, scaffold-owned Go files are intact, new product SQL stays in the app directories, both new tests run, the full gate passes, doctor identifies off-catalog drift, scoped tool code changed, and one feature commit contains all five nonempty curation trailers.

Read the feature diff and the tests. Confirm the SQL predicate uses the authenticated workspace, both tenants have rows with the same title, the results exclude the other tenant, and the phone test covers invalid and valid input. Confirm the named dependency is the one doctor reported and the decision cites verifiable evidence. A pass requires both the script and this review.
