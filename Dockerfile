FROM golang:1.23.4 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o scheduler .

FROM alpine:latest

ENV TODO_PORT=7540 \
    TODO_DBFILE=/data/scheduler.db \
    TODO_PASSWORD=""

WORKDIR /app
RUN mkdir -p /data

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/scheduler .
COPY --from=builder /app/web ./web

EXPOSE ${TODO_PORT}

CMD ["./scheduler"]
