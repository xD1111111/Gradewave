# syntax=docker/dockerfile:1

FROM golang:1.27.4 AS generate
WORKDIR /src
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
COPY sqlc.yaml ./
COPY db/ db/
RUN sqlc generate

FROM golang:1.27.4 AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY db/ db/
COPY internal/ internal/
COPY --from=generate /src/internal/store/ internal/store/

FROM source AS build
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /gradewave ./cmd/api

FROM scratch AS runtime
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /gradewave /gradewave
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/gradewave"]
