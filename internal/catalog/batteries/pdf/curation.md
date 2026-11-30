# Curation review, 2026-11-30

## 18. PDF generation — ADOPT · HTML/Office rendering battery

Use **Gotenberg** over private HTTP; no Go module in the application. Chromium renders existing HTML/CSS templates and LibreOffice handles Office inputs. Pin the image and fonts; compare rendered fixtures when upgrading.
- **Evidence:** [Gotenberg 9.10.3](https://github.com/gotenberg/gotenberg/releases/tag/v9.10.3) (2026-11-27; HTTP; server build Go 1.27.4). [MIT; 13,677 stars; last commit 2026-11-29](https://github.com/gotenberg/gotenberg); [issues 8 open / 38 closed](https://github.com/gotenberg/gotenberg/issues). OSV 0; [Scorecard 5.5](https://api.securityscorecards.dev/projects/github.com/gotenberg/gotenberg).
- [maroto/v2](https://github.com/johnfercher/maroto): better for a fixed-layout invoice without a sidecar, but requires re-expressing layout in Go. [Typst](https://typst.app/): good for print-first templates, not HTML/Office compatibility.
- Risk: external renderer, CPU/memory and network access. Disable remote resources unless required; impose timeouts and concurrency limits. OSV below is the server Go module only, not Chromium, LibreOffice or the image.
