FROM golang:1.24-alpine AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /banking-system-go ./cmd/server

FROM alpine:3.20

WORKDIR /app
COPY --from=build /banking-system-go /app/banking-system-go

EXPOSE 8081
ENTRYPOINT ["/app/banking-system-go"]
