# First Processed Message

In about ten minutes, get a flow running and send your first message through it.

## 1. Start the server

```bash
docker compose up -d --build --wait
```

Wait for the server to be ready:

```bash
until curl -fsS http://127.0.0.1:8080/api/openapi.yaml >/dev/null; do sleep 1; done
```

The server runs on `http://127.0.0.1:8080` with PostgreSQL 16. Default user: `admin`, password: `Weavster-dev-1`.

## 2. Build the CLI client

```bash
go build -o bin/weavster ./cmd/weavster
```

## 3. Describe a flow

Create a config-as-code file (e.g. `examples/getting-started/hello.yaml`) that defines a flow. The `hello` flow reads JSON, maps `patient.name` and `patient.mrn` to a greeting, and writes the result to a file:

```yaml
version: "1"
flows:
  hello:
    name: Hello
    transform:
      name: greet
      steps:
        - map: {from: patient.name, to: greeting.to}
        - map: {from: patient.mrn, to: greeting.mrn}
    destinations:
      - name: out
        type: file
        dir: /tmp/hello
```

## 4. Test it offline

Run the flow's transform on a sample message with no server:

```bash
bin/weavster test examples/getting-started
```

It prints JUnit XML; exit `0` means all cases pass.

## 5. Apply and start the flow

```bash
config apply "examples/getting-started/hello.yaml" first flow
flow deploy hello
flow start hello
```

## 6. Send your first message

```bash
curl -s -u admin:Weavster-dev-1 -H 'X-Weavster-CSRF: 1' http://127.0.0.1:8080/api/v1/flows/hello/messages -d '{"patient":{"name":"Ada Lovelace","mrn":"12345"}}'
```

Expected response:

```json
{"id":"1ef8fb26d76f9643c3d95db0a90bb97f","status":"sent"}
```

`sent` means the message was stored, transformed, and delivered to the file destination.

## Read the result

```bash
curl -s -u admin:Weavster-dev-1 -H 'X-Weavster-CSRF: 1' 'http://127.0.0.1:8080/api/v1/messages/1ef8fb26d76f9643c3d95db0a90bb97f/content?part=transformed'
```

```json
{"greeting":{"mrn":"12345","to":"Ada Lovelace"},"patient":{"mrn":"12345","name":"Ada Lovelace"}}
```

## Next steps

- [Processing messages](processing-messages.md): sources, transforms, destinations, retries, and searching messages.
- [Config-as-code](config-as-code.md) and [CI/CD](ci-cd.md): plan and apply from your repository.
- [Authentication](authentication.md): users and permissions.