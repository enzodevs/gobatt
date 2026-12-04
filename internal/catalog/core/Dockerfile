# gobatt:begin core
FROM golang:@@toolchain@@ AS build
WORKDIR /src
COPY . .
# Every command under cmd/ ships: server, migrate and any product console.
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/...
@@dockerstages@@FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /
ENTRYPOINT ["/server"]
# gobatt:end core
@@dockerfile@@