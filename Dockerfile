# Build stage
FROM golang:1.25.7-alpine AS builder

WORKDIR /app

# Copia os arquivos do projeto
COPY go.mod go.sum* ./
COPY . .

# Compila a aplicação
RUN go build -o api ./...

# Runtime stage
FROM alpine:latest

WORKDIR /root/

# Copia o binário compilado do estágio anterior
COPY --from=builder /app/api .

# Expõe a porta 8080
EXPOSE 8080

# Command para executar a aplicação
CMD ["./api"]
