# Pomra — multi-stage image (Linux). Core binary only; nothing mandatory at runtime.
FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/pomra ./cmd/pomra

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/pomra /usr/local/bin/pomra
LABEL org.opencontainers.image.title="Pomra" \
      org.opencontainers.image.description="Local Evidence→Verdict CLI for payment webhooks. Not a gateway." \
      org.opencontainers.image.vendor="Pouya Ghourchiani" \
      org.opencontainers.image.authors="Pouya Ghourchiani <pouya@pouyagh.ir>" \
      org.opencontainers.image.url="https://ghourchiani.ir/projects/pomra" \
      org.opencontainers.image.source="https://github.com/BTF-Kabir-2020/pomra" \
      org.opencontainers.image.documentation="https://github.com/BTF-Kabir-2020/pomra#readme" \
      org.opencontainers.image.licenses="Apache-2.0"
USER nobody
ENTRYPOINT ["pomra"]
CMD ["explain"]
