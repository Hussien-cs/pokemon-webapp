# Build a static Go binary; no third-party Go packages are required.
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /pokedex .

# Only the binary and the static website go into the runtime image.
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /pokedex /app/pokedex
COPY web/ /app/web/
USER 10001:10001
EXPOSE 8000
CMD ["/app/pokedex"]
