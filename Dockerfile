FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN GOOS=linux go build -a -o -race ./mecaniflow .

FROM alpine:latest

COPY --from=builder /app/mecaniflow ./

RUN chmod +x ./mecaniflow

EXPOSE 8080

ENTRYPOINT ["./mecaniflow"]