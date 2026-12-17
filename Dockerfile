# One image recipe for every Go service:
#   docker build --build-arg SVC=user-svc -t golan/user-svc .
FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG SVC
RUN test -n "$SVC" || (echo "build-arg SVC is required" >&2; exit 1)
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./services/$SVC/cmd/$SVC

# Distroless static: no shell, no package manager, runs as non-root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
USER nonroot:nonroot
EXPOSE 9000 8080
ENTRYPOINT ["/app"]
