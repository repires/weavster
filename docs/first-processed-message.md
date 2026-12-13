# First processed message

In under ten minutes, run a server, apply a minimal flow, and send a message that is
transformed and delivered to a file destination.

## Prerequisites

- Go >= 1.22
- Docker (with Compose) — or run the server binary directly

## 1. Start the server

```bash
docker compose up -d --build --wait
```

The server starts on `http://127.0.0.1:8080` with an `admin` user and the
development password `Weavster-dev-1`.

## 2. Build the CLI binary

```bash
go build -o bin/weavster ./cmd/weavster
```

## 3. Apply a minimal flow

```bash
bin/weavster -a http://127.0.0.1:8080 -u admin -p Weavster-dev-1 -s examples/getting-started/setup.txt
```

`examples/getting-started/setup.txt` applies `examples/getting-started/hello.yaml`,
then deploys and starts the new flow:

```text
config apply "examples/getting-started/hello.yaml" first flow
flow deploy hello
flow start hello
```

The flow `hello` reads a JSON message, copies `patient.name` and `patient.mrn`
into a `greeting` object, and writes the result to `/tmp/hello` inside the
server container.

## 4. Send a message

```bash
curl -s -u admin:Weavster-dev-1 -H 'X-Weavster-CSRF: 1' \
  http://127.0.0.1:8080/api/v1/flows/hello/messages \
  -d '{"patient":{"name":"Ada Lovelace","mrn":"12345"}}'
```

Response:

```json
{"id":"1ef8fb26d76f9643c3d95db0a90bb97f","status":"sent"}
```

`sent` means the message was stored, transformed, and delivered to the file
destination.

## 5. Verify the transformed message

```bash
curl -s -u admin:Weavster-dev-1 -H 'X-Weavster-CSRF: 1' \
  'http://127.0.0.1:8080/api/v1/messages/1ef8fb26d76f9643c3d95db0a90bb97f/content?part=transformed'
```

```json
{"greeting":{"mrn":"12345","to":"Ada Lovelace"},"patient":{"mrn":"12345","name":"Ada Lovelace"}}
```

The `greeting` fields are populated by the flow's transform.

## 6. Clean up

```bash
docker compose down -v
```

This removes the containers and the database volume, starting fresh on the next
`docker compose up`.

---

**Limitation:** The in-memory store loses users and flow state on restart. For
persistent use, configure `store.dialect: postgres` and a PostgreSQL connection.

## Next steps

- [Processing messages](processing-messages.md): sources, transforms, destinations,
  retries, and searching messages.
- [Config-as-code](config-as-code.md): plan and apply from your repository.
- [Authentication](authentication.md): users and permissions.
