# syntax=docker/dockerfile:1
FROM golang:1.24 as builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o tasksync ./cmd/tasksync

FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=builder /app/tasksync /tasksync
COPY --from=builder /app/migrations /migrations
ENV HTTP_PORT=8080
EXPOSE 8080
ENTRYPOINT ["/tasksync"]
