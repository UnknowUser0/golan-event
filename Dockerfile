# One image recipe for every Go service:
#   docker build --build-arg SVC=user-svc -t golan/user-svc .
FROM golang:1.27.5-alpine AS src
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .

FROM src AS build
ARG SVC
RUN test -n "$SVC" || (echo "build-arg SVC is required" >&2; exit 1)
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./services/$SVC/cmd/$SVC

# End-to-end test binary (make e2e). Built from the same sources so it
# always matches the services it tests.
FROM src AS e2e-build
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go test -c -tags e2e -o /out/e2e ./e2e

FROM gcr.io/distroless/static-debian12:nonroot AS e2e
COPY --from=e2e-build /out/e2e /e2e
USER nonroot:nonroot
ENTRYPOINT ["/e2e", "-test.v"]

# Service image: the default (last) stage.
# Distroless static: no shell, no package manager, runs as non-root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
USER nonroot:nonroot
EXPOSE 9000 8080
ENTRYPOINT ["/app"]
