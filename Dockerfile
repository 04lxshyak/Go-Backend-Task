FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /user-dob-api ./cmd/server

FROM alpine:3.20

WORKDIR /app
COPY --from=builder /user-dob-api /usr/local/bin/user-dob-api

EXPOSE 8080
CMD ["user-dob-api"]
