# Curation review, 2026-11-30

## 19. Images — ADOPT · image battery

**Stdlib is enough** for JPEG/PNG/GIF decode, dimensions, crop/draw and re-encoding (`image`, `image/draw`). Use `DecodeConfig` before full decode, cap bytes and pixels, and reject unsupported formats explicitly.
- **Evidence:** [Go stdlib 1.27.4](https://go.dev/doc/devel/release#go1.27.4) (2026-11-10; toolchain). [BSD-3-Clause; 139,960 stars; last commit 2026-11-27](https://github.com/golang/go); [issues 9,198 open / ≥64 closed](https://github.com/golang/go/issues). OSV 0; [Scorecard 6.2](https://api.securityscorecards.dev/projects/github.com/golang/go).
- [govips](https://github.com/davidbyttow/govips): trial for high-throughput resizing, color profiles or WebP/AVIF; CGO + libvips increases build/deployment cost. [disintegration/imaging](https://github.com/disintegration/imaging): simple pure-Go filters but avoid for basic decoding; [x/image/draw](https://pkg.go.dev/golang.org/x/image/draw) is a narrower choice for resampling.
- Risk: decoded pixel memory dwarfs upload size. Do not promise orientation correction or metadata retention from stdlib decode/re-encode.
