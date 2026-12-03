# gobatt:begin core
FROM golang:@@toolchain@@ AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server && CGO_ENABLED=0 go build -o /migrate ./cmd/migrate
@@dockerstages@@FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /server /server
COPY --from=build /migrate /migrate
ENTRYPOINT ["/server"]
# gobatt:end core
@@dockerfile@@