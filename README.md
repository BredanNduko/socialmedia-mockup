# Forum

A lightweight web forum built with Go and SQLite that allows users to register, log in, create posts, and participate in discussions through a simple, responsive interface.

Built by a team of four at Zone01 Kisumu.

## Run it

You need Go 1.25 or newer and a C compiler (for SQLite).

```bash
go run .        # http://localhost:8080
go test ./...
```

The database, `forum.db`, is created the first time you start it. Set `PORT` to use another port.

With Docker:

```bash
make docker-build
make docker-run
```

## What's inside

| Folder | What it does |
| --- | --- |
| `handlers/` | Pages for accounts, posts, replies, likes and categories |
| `middleware/` | Sessions and the signed-in user |
| `models/` | Users, posts and replies |
| `templates/`, `static/` | HTML and CSS |
