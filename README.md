# TASK-API

Task API in Go: `jwt` `tasks` `ownership` `pagination`

## Run

```bash
docker compose up -d
docker compose exec -T db psql -U user -d db < schema.sql
DATABASE_URL="postgres://user:pass@localhost:5432/db" JWT_SECRET=secret go run .
```

## Endpoints

<table width=100%>
	<tr>
		<th>Method</th>
		<th>Path</th>
		<th>Auth</th>
		<th>Success</th>
	</tr>
	<tr>
		<td>GET</td>
		<td><code>/health</code></td>
		<td>no</td>
		<td>200</td>
	</tr>
	<tr>
		<td>GET</td>
		<td><code>/me</code></td>
		<td>Bearer token</td>
		<td>200 + user_id</td>
	</tr>
	<tr>
		<td>GET</td>
		<td><code>/tasks?limit=10&amp;offset=0</code></td>
		<td>Bearer token</td>
		<td>200 + list</td>
	</tr>
	<tr>
		<td>POST</td>
		<td><code>/tasks</code></td>
		<td>Bearer token</td>
		<td>201 + task</td>
	</tr>
	<tr>
		<td>GET</td>
		<td><code>/tasks/{id}</code></td>
		<td>Bearer token</td>
		<td>200 + task</td>
	</tr>
	<tr>
		<td>PATCH</td>
		<td><code>/tasks/{id}</code></td>
		<td>Bearer token</td>
		<td>200 + task</td>
	</tr>
	<tr>
		<td>DELETE</td>
		<td><code>/tasks/{id}</code></td>
		<td>Bearer token</td>
		<td>204</td>
	</tr>
</table>

## Token

```bash
TOKEN=$(JWT_SECRET=secret go run ./cmd/token 1)
```

## Tests

```bash
go test ./... -v -count=1
```

Database tests need `TEST_DATABASE_URL`, otherwise they are skipped.
