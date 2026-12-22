# GoNotePad - Praticando Arquitetura

Manage timestamped notes through an injectable SQLite repository.

## Run locally

With Go 1.25 or newer, run `go test -race ./...` and `go run .`.

Use GET or POST on http://127.0.0.1:8080/notes with JSON such as `{"title":"Plan","content":"Book a train"}`. GET, PUT and DELETE use the item ID as a path segment. SQLite needs CGO and a C compiler.

## Project structure

The internal domain owns validation. Application services depend on a repository interface. Storage and HTTP packages implement the outer boundaries.

## Verification

Run `go test -race ./...` and `go vet ./...`.

<!-- fluxo -->
## Notas em SQLite

Crie uma nota de viagem, liste o caderno e recupere a nota pelo ID. Atualize o conteúdo e exclua o registro.

### Regras de negócio

- Título e conteúdo precisam ter comprimento maior que zero. O corpo JSON é lido com limite de 65.536 bytes.
- O cadastro define ID e data de criação em UTC. A edição preserva ambos. As notas são gravadas em SQLite.

### Fluxo HTTP verificado

| Etapa | Ação | Requisição | HTTP |
| ---: | --- | --- | ---: |
| 1 | Criar registro | `POST /notes` | 201 |
| 2 | Listar registros | `GET /notes` | 200 |
| 3 | Consultar por ID | `GET /notes/{id}` | 200 |
| 4 | Atualizar dados | `PUT /notes/{id}` | 200 |
| 5 | Remover registro | `DELETE /notes/{id}` | 204 |

### Swagger e exemplos

O [contrato OpenAPI](docs/fluxo/openapi.json) reúne as operações do exemplo e as respostas da execução local em `http://127.0.0.1:8080`.

<details>
<summary>Abrir o contrato no Swagger UI local</summary>

Na raiz do repositório, execute o comando abaixo e abra [o Swagger UI](http://127.0.0.1:8091). O contêiner serve a documentação. Inicie a aplicação separadamente para consultar as rotas. As chamadas pelo navegador dependem das permissões de origem da API.

```sh
docker run --rm -p 127.0.0.1:8091:8080 \
  -v "$PWD/docs/fluxo:/exemplos:ro" \
  -e SWAGGER_JSON=/exemplos/openapi.json swaggerapi/swagger-ui
```

</details>

**1. Swagger UI com as operações de notas em sqlite**

![Swagger UI com as operações de notas em sqlite](docs/fluxo/1.png)

**2. Criar registro no Swagger UI**

![Criar registro no Swagger UI](docs/fluxo/2.png)
<!-- /fluxo -->
