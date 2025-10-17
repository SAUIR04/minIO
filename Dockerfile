
FROM golang:1.24-alpine
WORKDIR /app

# Install git and certs for module downloads
RUN apk add --no-cache git ca-certificates && update-ca-certificates

# Use a non-Google proxy to avoid TLS to storage.googleapis.com issues
ENV GOPROXY=https://goproxy.io,direct

# Cache modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN go build -o main .

EXPOSE 8080

CMD ["./main"]

