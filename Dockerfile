# Build stage
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o ascii-web-server .

# Run stage
FROM alpine:3.22
LABEL maintainer="Nada (gingererku)" \
      version="1.0" \
      description="ASCII Art Web Server"
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /app/ascii-web-server ./
COPY --from=builder /app/templates/ ./templates/
COPY --from=builder /app/static/ ./static/
COPY --from=builder /app/*.txt ./
USER app
EXPOSE 8080
CMD ["./ascii-web-server"]
