# Curation review, 2026-11-30

## 17. Spreadsheets — ADOPT · XLSX battery

Use **Excelize v2** for worksheets, styles and streaming large exports. Distinguish explicit formula cells from untrusted text; bound archive expansion, row count and worker memory on import.
- **Evidence:** [`github.com/xuri/excelize/v2` v2.11.1](https://proxy.golang.org/github.com/xuri/excelize/v2/@v/v2.11.1.info) (2026-11-02; Go ≥1.26.0). [BSD-3-Clause; 21,161 stars; last commit 2026-11-30](https://github.com/qax-os/excelize); [issues 126 open / 12 closed](https://github.com/qax-os/excelize/issues). OSV 0; [Scorecard 6.9](https://api.securityscorecards.dev/projects/github.com/qax-os/excelize).
- Stdlib [`encoding/csv`](https://pkg.go.dev/encoding/csv) is enough for flat interchange; no formatting, typed cells or multiple sheets. Don't generate XLSX for a CSV requirement.
- Risk: compressed uploads and resource spikes; verify the generated workbook with representative spreadsheet clients.
