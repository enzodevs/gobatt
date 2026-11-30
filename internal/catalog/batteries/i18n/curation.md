# Curation review, 2026-11-30

## 13. Internationalization — ADOPT · localization battery

Use **go-i18n/v2** for message catalogs/plurals and **x/text/language** for matching locales. Keep stable message IDs, a declared fallback locale, and CI checks for missing placeholders/translations.
- **Evidence:** [`github.com/nicksnyder/go-i18n/v2` v2.7.0](https://proxy.golang.org/github.com/nicksnyder/go-i18n/v2/@v/v2.7.0.info) (2026-10-27; Go ≥1.26.0). [MIT; 3,556 stars; last commit 2026-10-28](https://github.com/nicksnyder/go-i18n); [issues 3 open / 1 closed](https://github.com/nicksnyder/go-i18n/issues). OSV 0; [Scorecard 4.1](https://api.securityscorecards.dev/projects/github.com/nicksnyder/go-i18n).
- **Evidence:** [`golang.org/x/text` v0.44.0](https://proxy.golang.org/golang.org/x/text/@v/v0.44.0.info) (tag 2026-11-09; Go ≥1.26.0). [BSD-3-Clause; 814 stars; last commit 2026-11-17](https://github.com/golang/text); [issues 0 open / 0 closed](https://github.com/golang/text/issues). OSV 0; [Scorecard 5](https://api.securityscorecards.dev/projects/github.com/golang/text).
- `x/text` alone is enough for negotiation/formatting without translated catalogs. A `map[string]string` misses locale-specific plural rules. Risk: uneven translation coverage and dependency Go-floor changes; x/text issues are handled in [golang/go](https://github.com/golang/go/issues).
