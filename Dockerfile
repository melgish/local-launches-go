# spell-checker: ignore ldflags
FROM golang:1.26.4-trixie AS build
WORKDIR /build

# Get/Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy Source
COPY *.go ./
COPY www/* ./www/

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w" -o ./local-launches

# Final stage
FROM scratch
WORKDIR /app
COPY --from=build /usr/bin/curl /usr/bin/curl
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /build/local-launches .
USER 65534:65534
ENTRYPOINT ["/app/local-launches"]