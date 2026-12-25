# syntax=docker/dockerfile:1

FROM ghcr.io/jdx/mise:2026.10.15-debian AS build
WORKDIR /src
ENV GOPATH=/go \
    GOTOOLCHAIN=local \
    MISE_TRUSTED_CONFIG_PATHS=/src

COPY mise.toml ./
RUN mise install && mise reshim

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod,id=jobdeck-go-mod \
    --mount=type=cache,target=/root/.cache/go-build,id=jobdeck-go-build \
    go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN --mount=type=cache,target=/go/pkg/mod,id=jobdeck-go-mod \
    --mount=type=cache,target=/root/.cache/go-build,id=jobdeck-go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/demo ./cmd/server && \
    CGO_ENABLED=0 go-licenses save ./cmd/server --ignore github.com/air-hand-org/jobdeck-demo --save_path /out/third_party

FROM gcr.io/distroless/base-debian12:nonroot
COPY --from=build /out/demo /demo
COPY LICENSE /LICENSE
COPY --from=build /out/third_party /third_party
USER nonroot:nonroot
ENTRYPOINT ["/demo"]
