FROM golang:1.26-alpine AS builder
WORKDIR /app

# go.sum is optional while the module has no dependencies.
COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mecaniflow ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

COPY --from=builder /out/mecaniflow ./mecaniflow

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["./mecaniflow"]
