FROM golang:bookworm AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /scheduler ./cmd/scheduler

FROM ubuntu:latest

WORKDIR /app

COPY --from=builder /scheduler .
COPY web ./web

ENV TODO_PORT=7540 \
    TODO_DBFILE=/app/scheduler.db \
    TODO_PASSWORD=""

EXPOSE 7540

CMD ["./scheduler"]