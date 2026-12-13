# Quick start

Make a first flow, start it, send it one message, and check the result.
You need Docker (with Compose), Go 1.22 or later, and a checkout of the
repository. The files are in `examples/quick-start/`.

## 1. Start the server and build the client

```bash
docker compose up -d --build --wait
until curl -fsS http://127.0.0.1:8080/api/openapi.yaml >/dev/null; do sleep 1; done
go build -o bin/weavster ./cmd/weavster
```

The server runs at `http://127.0.0.1:8080` with user `admin` and password
`Weavster-dev-1` (local development only).

## 2. Look at the flow and test it offline

`examples/quick-start/hello.yaml` defines one flow, `quickstart`. It copies
`patient.name` to `greeting.to` and writes the message to a file.

`examples/quick-start/hello.test.yaml` says what the flow must make of one
sample message. Run it with no server involved:

```bash
bin/weavster test examples/quick-start
```

Every case passes and the command exits `0`.

## 3. Apply the flow and start it

`examples/quick-start/setup.txt` applies the file, then deploys and starts
the flow:

```bash
bin/weavster -a http://127.0.0.1:8080 -u admin -p Weavster-dev-1 -s examples/quick-start/setup.txt
```

The last line of output lists the flow as `started`.

## 4. Send a message

```bash
curl -s -u admin:Weavster-dev-1 -H 'X-Weavster-CSRF: 1' http://127.0.0.1:8080/api/v1/flows/quickstart/messages -d '{"patient":{"name":"Ada Lovelace","mrn":"12345"}}'
```

The reply holds the message id and `"status":"sent"`.

## 5. Check the transformed output

Read the transformed message with the id from the reply:

```bash
curl -s -u admin:Weavster-dev-1 -H 'X-Weavster-CSRF: 1' 'http://127.0.0.1:8080/api/v1/messages/<id>/content?part=transformed'
```

```json
{"greeting":{"to":"Ada Lovelace"},"patient":{"mrn":"12345","name":"Ada Lovelace"}}
```

`greeting.to` holds the copied name. The same message is in `/tmp/quickstart`
inside the server container; copy it out with
`docker compose cp weavster:/tmp/quickstart ./quickstart-out`.

For the full tour (offline test explained, web UI, starting over), see
[Getting started](getting-started.md).
