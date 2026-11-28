# Dev: runs from source; compose.dev.yaml bind-mounts the repo over /src.
FROM golang:1.25 AS dev
WORKDIR /src
COPY . .
CMD ["go", "run", "./cmd/kira"]

# Build the static binary.
FROM golang:1.25 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/kira ./cmd/kira

# Prod: only the binary, no shell, non-root.
FROM gcr.io/distroless/static-debian12:nonroot AS prod
COPY --from=build /out/kira /kira
ENTRYPOINT ["/kira"]
