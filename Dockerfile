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
USER nobody
ENTRYPOINT ["pomra"]
CMD ["explain"]
