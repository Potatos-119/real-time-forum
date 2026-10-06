FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
RUN apk add --no-cache gcc musl-dev

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o forum .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/forum .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
COPY --from=builder /app/database/createtables.sql ./database/createtables.sql

EXPOSE 8080

CMD ["./forum"]