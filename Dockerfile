# Build stage
FROM golang:1.25-bookworm AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    git ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X github.com/nikogura/terraform-monitor/cmd.Version=${VERSION}" \
    -o /bin/terraform-monitor .

# Runtime stage
FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.source="https://github.com/nikogura/terraform-monitor"
LABEL org.opencontainers.image.description="Terraform drift detection service with Prometheus metrics"
LABEL org.opencontainers.image.licenses="MIT"

COPY --from=builder /bin/terraform-monitor /terraform-monitor

EXPOSE 9090

USER nonroot:nonroot

ENTRYPOINT ["/terraform-monitor"]
CMD ["serve", "--config", "/etc/terraform-monitor/config.yaml"]
