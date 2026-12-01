# Scaffold timings for lockset 2026.11.1

On Linux amd64, [`tests/cold.sh`](https://github.com/enzodevs/gobatt/blob/v0.1.9/tests/cold.sh) measured 67 seconds for core and 232 seconds for the default scaffold with `--with ai,rag`. Each command started with its own empty Go module, Go build and pnpm store directories. The host tools and pre-pulled service images were available for both runs. Each measurement includes generation, the full gate, service cleanup and the first commit.

The release matrix measured 55.4 seconds for core and 107.2 seconds for the default scaffold with `--with ai,rag` using warm caches. The warm-cache acceptance limit is 180 seconds per scaffold. CI warms both configurations before measuring. The fresh-cache measurements are observations on this host.
