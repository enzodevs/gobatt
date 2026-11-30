# Linter selection for lockset 2026.11.6

Round 6 measured golangci-lint v2.15.0 on gobatt and on a generated project with auth-oidc, chat, rag, webhooks and payments. Counts are findings before fixes.

| Linter | Generated project | Toolkit | Decision |
| --- | ---: | ---: | --- |
| musttag | 1 | 4 | Adopt. Explicit JSON tags preserve wire names when Go fields are renamed. |
| nilnil | 0 | 0 | Adopt for pointers, functions, interfaces and channels. A nil map is a valid empty result. |
| recvcheck | 0 | 0 | Adopt. Methods on a type must use a consistent receiver kind. |
| exhaustruct | 138 | 37 | Reject. Requiring every field in option structs and test literals obscures intentional Go zero values. The measured analyzer is also deprecated in favor of exhaustruct_v5. |
