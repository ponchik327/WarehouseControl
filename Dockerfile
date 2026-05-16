FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/warehouse ./cmd/warehouse

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/warehouse /app/warehouse
COPY config.yaml /app/config.yaml
COPY web /app/web
COPY migrations /app/migrations
EXPOSE 8080
ENTRYPOINT ["/app/warehouse", "-config=/app/config.yaml", "-web=/app/web"]
