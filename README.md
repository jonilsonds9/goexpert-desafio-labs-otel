# Desafio Labs - implementação do OTEL + Zipkin

Sistema em Go que recebe um CEP, identifica a cidade e retorna o clima atual (temperatura em graus Celsius, Fahrenheit e Kelvin)
e a cidade, implementando OTEL (Open Telemetry) e Zipkin.

## Como rodar o projeto localmente

### Pré-requisitos

- Go 1.24 ou superior
- Docker e Docker Compose (obrigatório para rodar o Zipkin e o collector OTEL)
- Chaves de API:
  - [WeatherAPI](https://www.weatherapi.com/) - Para consultar temperatura
  - [OpenWeatherMap](https://openweathermap.org/api) - Para geocoding (obter lat/lon)

### Configuração

1. **Clone o repositório**

2. **Configure as variáveis de ambiente para o Service B**

Crie um arquivo `.env` dentro da pasta `service-b`:

```bash
cd service-b
cp .env.example .env
```

Edite o arquivo `.env` e adicione suas chaves de API:

```env
PORT=8081
WEATHERAPI_KEY=sua_chave_weatherapi_aqui
OPENWEATHERMAP_API_KEY=sua_chave_openweathermap_aqui
```

### Executando com Docker Compose (Recomendado)

1. **Build e inicie todos os serviços (incluindo Zipkin e OTEL Collector)**

Na raiz do projeto, execute:

```bash
docker-compose up --build
```

Isso irá iniciar:
- **Zipkin** na porta `9411` - Interface de visualização de traces
- **OTEL Collector** na porta `4317/4318` - Coleta telemetria
- **Service A** na porta `8080` - Serviço de input
- **Service B** na porta `8081` - Serviço de orquestração

2. **Acesse o Zipkin**

Abra no navegador: http://localhost:9411

3. **Teste a aplicação**

Faça uma requisição POST para o Service A:

```bash
curl -X POST http://localhost:8080/api/cep \
  -H "Content-Type: application/json" \
  -d '{"cep": "01153000"}'
```

Resposta esperada (sucesso):
```json
{
  "city": "São Paulo",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

4. **Visualize o trace no Zipkin**

- Acesse http://localhost:9411
- Clique em "Run Query"
- Veja os traces distribuídos entre Service A e Service B
- Clique em um trace para ver detalhes dos spans

## Descrição do desafio

**Objetivo**: Desenvolver um sistema em Go que receba um CEP, identifica a cidade e retorna o clima atual 
(temperatura em graus celsius, fahrenheit e kelvin) juntamente com a cidade. Esse sistema deverá implementar 
OTEL(Open Telemetry) e Zipkin.

Baseado no cenário conhecido "Sistema de temperatura por CEP" denominado **Serviço B**, será incluso um 
novo projeto, denominado **Serviço A**.

**Requisitos - Serviço A (responsável pelo input)**:

- O sistema deve receber um input de 8 dígitos via POST, através do schema:  { "cep": "29902555" }
- O sistema deve validar se o input é valido (contem 8 dígitos) e é uma STRING
  - Caso seja válido, será encaminhado para o **Serviço B** via HTTP
  - Caso não seja válido, deve retornar:
    - Código HTTP: **422**
    - Mensagem: **invalid zipcode**

**Requisitos - Serviço B (responsável pela orquestração)**:

- O sistema deve receber um CEP válido de 8 digitos
- O sistema deve realizar a pesquisa do CEP e encontrar o nome da localização, a partir disso, deverá retornar as temperaturas e formata-lás em: Celsius, Fahrenheit, Kelvin juntamente com o nome da localização.
- O sistema deve responder adequadamente nos seguintes cenários:
  - Em caso de sucesso:
    - Código HTTP: **200**
    - Response Body: { "city: "São Paulo", "temp_C": 28.5, "temp_F": 28.5, "temp_K": 28.5 }
  - Em caso de falha, caso o CEP não seja válido (com formato correto):
    - Código HTTP: **422**
    - Mensagem: **invalid zipcode**
  - Em caso de falha, caso o CEP não seja encontrado:
    - Código HTTP: **404**
    - Mensagem: **can not find zipcode**

Após a implementação dos serviços, adicione a implementação do OTEL + Zipkin:

- Implementar tracing distribuído entre Serviço A - Serviço B
- Utilizar span para medir o tempo de resposta do serviço de busca de CEP e busca de temperatura

**Dicas**:

- Utilize a API viaCEP (ou similar) para encontrar a localização que deseja consultar a temperatura: https://viacep.com.br/
- Utilize a API WeatherAPI (ou similar) para consultar as temperaturas desejadas: https://www.weatherapi.com/
- Para realizar a conversão de Celsius para Fahrenheit, utilize a seguinte fórmula: F = C * 1,8 + 32
- Para realizar a conversão de Celsius para Kelvin, utilize a seguinte fórmula: K = C + 273
  - Sendo F = Fahrenheit
  - Sendo C = Celsius
  - Sendo K = Kelvin
- Para dúvidas da implementação do OTEL, você pode clicar aqui
- Para implementação de spans, você pode clicar aqui
- Você precisará utilizar um serviço de collector do OTEL
- Para mais informações sobre Zipkin, você pode clicar aqui

**Entrega**:

- O código-fonte completo da implementação.
- Documentação explicando como rodar o projeto em ambiente dev.
- Utilize docker/docker-compose para que possamos realizar os testes da sua aplicação.