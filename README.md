# Parts API

API para gerenciamento de peças, controle de estoque e priorização de reposição, com métricas expostas para o Prometheus e um dashboard de exemplo para o Grafana.

## Pré-requisitos

Antes de iniciar o projeto, certifique-se de ter instalado e em execução na sua máquina:

- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

Todo o projeto é orquestrado via `docker compose`, então não é necessário instalar dependências manualmente (Go, banco de dados, etc.) — tudo sobe através dos containers.

## Como iniciar o projeto

O projeto conta com um `Makefile` que encapsula os principais comandos do Docker Compose. Os comandos disponíveis são:

| Comando | Descrição |
|---|---|
| `make up` | Sobe todos os containers em background, buildando as imagens se necessário |
| `make down` | Para e remove todos os containers |
| `make build` | Builda as imagens dos serviços sem subir os containers |
| `make rebuild-api` | Recria (force-recreate) apenas o container `part-api`, útil após alterações no código da API |
| `make logs` | Exibe os logs de todos os containers em tempo real (`-f`) |
| `make test` | Executa os testes do projeto (`go test -v ./...`) |

### Subindo o projeto

Para iniciar todo o ambiente, execute:

```bash
make up
```

Esse comando builda as imagens necessárias e sobe os containers em modo *detached* (background).

### Acompanhando os logs

```bash
make logs
```

### Recriando apenas a API

Caso você tenha feito alguma alteração no código da API e queira recriar apenas esse serviço, sem derrubar os demais containers:

```bash
make rebuild-api
```

### Rodando os testes

```bash
make test
```

### Derrubando o ambiente

```bash
make down
```

## Requisições

Abaixo estão os principais endpoints da API, com exemplos de requisição via `curl` prontos para copiar e executar. Por padrão, a API fica disponível em `http://localhost:8080`.

### Criar peça

```bash
curl --request POST \
  --url http://localhost:8080/parts/create \
  --header 'Content-Type: application/json' \
  --data '{
	"name": "vela",
	"category": "componente",
	"currentStock": 22,
	"minimumStock": 2,
	"averageDailySales": 0,
	"leadTimeDays": 50,
	"unitCost": 45.90,
	"criticalityLevel": 4
}'
```

### Atualizar peça

```bash
curl --request PUT \
  --url http://localhost:8080/parts/update \
  --header 'Content-Type: application/json' \
  --data '{
  "id": "a2fdf529-876d-11f1-871d-0242ac140005",
  "name": "Pastilha de Freio Premium",
  "category": "acessório para carro",
  "currentStock": 8,
  "minimumStock": 20,
  "averageDailySales": 3,
  "leadTimeDays": 3,
  "unitCost": 55.00,
  "criticalityLevel": 5
}'
```

### Deletar peça

```bash
curl --request DELETE \
  --url http://localhost:8080/parts/delete/a2fdf529-876d-11f1-871d-0242ac140005
```

> Substitua o UUID no final da URL pelo `id` da peça que deseja remover.

### Listar peças

```bash
curl --request GET \
  --url http://localhost:8080/parts/list
```

### Prioridades de reposição

```bash
curl --request GET \
  --url http://localhost:8080/parts/restock/priorities
```

### Buscar peças por categoria

```bash
curl --request GET \
  --url 'http://localhost:8080/parts/category?category=freios'
```

> Substitua o valor de `category` pela categoria desejada.

## Métricas e Dashboard (Prometheus + Grafana)

A aplicação emite métricas que são coletadas pelo **Prometheus**, permitindo o monitoramento em tempo real do comportamento da API.

Para visualizar essas métricas de forma amigável, o projeto disponibiliza um dashboard de exemplo pronto para uso no **Grafana**, localizado no arquivo:

```
grafana_dashboard.json
```

### Importando o dashboard

1. Acesse o Grafana no seu navegador.
2. No menu lateral, vá em **Dashboards > New > Import**.
3. Faça upload do arquivo `grafana_dashboard.json` (ou cole o conteúdo do JSON).
4. Clique em **Import**.

Com o dashboard importado, é possível visualizar, entre outras informações:

- **Soma total de requisições** por endpoint;
- **P95 (percentil 95)** de latência das requisições, permitindo identificar gargalos de performance nos endpoints da API.