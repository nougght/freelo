FROM golang:1.27.3-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/freelo ./cmd

FROM golang:1.27.3-alpine AS goose-build
RUN CGO_ENABLED=0 GOBIN=/out go install -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' github.com/pressly/goose/v3/cmd/goose@v3.30.1

FROM alpine:3.23 AS migrate
COPY --from=goose-build /out/goose /usr/local/bin/goose
COPY internal/repository/migrations /migrations
USER nobody
ENTRYPOINT ["goose", "-dir", "/migrations"]
CMD ["up"]

FROM alpine:3.23 AS api
COPY --from=build /out/freelo /usr/local/bin/freelo
USER nobody
EXPOSE 8878
ENTRYPOINT ["freelo"]
