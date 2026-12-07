FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o api ./cmd/api
FROM alpine:3.20
RUN adduser -D -u 10001 app
USER app
COPY --from=build /app/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
