# Service A - CEP Input Service

Service A é responsável por receber requisições com CEP e encaminhá-las para o Service B.

## Funcionalidades

- Recebe requisições POST com CEP no formato JSON
- Valida se o CEP possui 8 dígitos numéricos
- Encaminha requisições válidas para o Service B
- Retorna respostas apropriadas para diferentes cenários

## Endpoints

### POST /api/cep

Recebe um CEP e retorna informações de clima.

**Request Body:**
```json
{
  "cep": "01153000"
}
```

**Response (Sucesso - 200):**
```json
{
  "city": "São Paulo",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

**Response (CEP inválido - 422):**
```
invalid zipcode
```

**Response (CEP não encontrado - 404):**
```
can not find zipcode
```

## Configuração

Crie um arquivo `.env` com as seguintes variáveis:

```env
PORT=8080
SERVICE_B_URL=http://localhost:8081
```

## Como executar

```bash
go run cmd/server/main.go
```

## Como testar

```bash
go test ./...
```

## Docker

```bash
docker build -t service-a .
docker run -p 8080:8080 -e SERVICE_B_URL=http://service-b:8081 service-a
```

