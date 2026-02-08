# OTEL Test API

API Go com suporte a OpenTelemetry (OTEL) e Jaeger para distributed tracing.

## Funcionalidades

- **Health Check** - Verifica status da API
- **Fetch Google** - Faz requisição para Google.com
- **Fetch URL** - Faz requisição para URL customizada
- **OpenTelemetry Integration** - Todos os endpoints enviam traces para Jaeger
- **Docker Compose** - Ambiente completo com API e Jaeger

## 🚀 Quick Start

### Subir a aplicação

```bash
docker-compose up -d
```

A API estará disponível em: `http://localhost:8080`
O Jaeger UI estará disponível em: `http://localhost:16686`

### Parar a aplicação

```bash
docker-compose down
```

### Ver logs

```bash
docker-compose logs -f api
docker-compose logs -f jaeger
```

## 📡 Endpoints da API

### 1. Health Check
Verifica o status da API

```bash
curl -X GET http://localhost:8080/
```

**Resposta:**
```json
{
  "status": "ok",
  "message": "API está funcionando corretamente"
}
```

### 2. Fetch Google
Faz uma requisição para google.com

```bash
curl -X GET http://localhost:8080/google
```

**Resposta:**
```json
{
  "status": "success",
  "message": "Requisição ao Google realizada com sucesso",
  "google_status": 200,
  "content_length": 15234
}
```

### 3. Fetch URL
Faz uma requisição para uma URL customizada

```bash
curl -X GET "http://localhost:8080/fetch?url=https://jsonplaceholder.typicode.com/todos/1"
```

**Resposta:**
```json
{
  "status": "success",
  "message": "Requisição para https://jsonplaceholder.typicode.com/todos/1 realizada com sucesso",
  "google_status": 200,
  "content_length": 298
}
```

## 🔍 Visualizando Traces no Jaeger

1. Abra o Jaeger UI: `http://localhost:16686`
2. Selecione o serviço `otel-test-api` no dropdown
3. Clique em "Find Traces"
4. Você verá todos os traces das requisições feitas na API

### O que é rastreado?

- **healthCheck** - Requisição GET para `/`
- **fetchGoogle** - Requisição GET para `/google`
- **fetchURL** - Requisição GET para `/fetch?url=...`

Cada trace inclui:
- Duração da operação
- Status (sucesso/erro)
- Erros capturados (se houver)
- Stack traces (em caso de erro)

## 🏗️ Estrutura do Projeto

```
.
├── main.go              # Código da API com OTEL
├── go.mod              # Dependências Go
├── go.sum              # Checksums das dependências
├── Dockerfile          # Build multi-stage para a API
├── docker-compose.yml  # Orquestração dos serviços
└── README.md           # Este arquivo
```

## 📦 Dependências

- **Go 1.25.7** - Linguagem de programação
- **OpenTelemetry** - Framework de distributed tracing
- **Jaeger** - Backend para armazenar e visualizar traces

## 🔧 Desenvolvimento

### Compilar localmente

```bash
go mod download
go build -o api .
```

### Executar localmente

```bash
./api
```

**Nota:** Para que os traces sejam enviados para Jaeger, o Jaeger deve estar rodando:

```bash
docker run -d \
  --name jaeger \
  -p 16686:16686 \
  -p 4318:4318 \
  jaegertracing/all-in-one
```

## 📝 Variáveis de Ambiente

- `PORT` - Porta da API (padrão: 8080)
- `JAEGER_ENDPOINT` - Endpoint do Jaeger (padrão: http://jaeger:4318)

## 🚨 Troubleshooting

### Jaeger UI não carrega
- Verifique se o container jaeger está rodando: `docker ps | grep jaeger`
- Acesse `http://localhost:16686` direto no navegador

### API não consegue conectar ao Jaeger
- Verifique se o container jaeger está saudável: `docker-compose ps`
- Confirme a variável `JAEGER_ENDPOINT` está correta
- Veja os logs: `docker-compose logs api`

### Traces não aparecem no Jaeger
- Aguarde alguns segundos após fazer as requisições
- Certifique-se que está selecionando o serviço correto (`otel-test-api`) no Jaeger UI
- Verifique os logs da API para erros de exportação

## 📚 Referências

- [OpenTelemetry Go Documentation](https://opentelemetry.io/docs/instrumentation/go/)
- [Jaeger Documentation](https://www.jaegertracing.io/docs/)
- [OpenTelemetry Semantic Conventions](https://opentelemetry.io/docs/specs/otel/protocol/exporter/)
