# Forum

A small forum written in Go with SQLite. People can sign up, write posts in a category, reply, and like posts and replies. Each page takes the colour of its category.

[Try it in your browser](https://bredan-nduko.vercel.app/demo/forum/). Nothing to install, and what you write stays with you.

Built by a team of four at Zone01 Kisumu.

## Run it

You need Go 1.25 or newer and a C compiler (for SQLite).

```bash
go run .        # http://localhost:8080
make test
```

The database, `forum.db`, is created the first time you start it. Set `PORT` to use another port.

With Docker:

```bash
make docker-build
make docker-run
```

## How accounts are kept safe

- Passwords are stored as bcrypt hashes.
- The sign-in cookie holds a random code that means nothing on its own, and logging out cancels it. Codes are kept in memory, so restarting the server signs everyone out.

## What's inside

| Folder | What it does |
| --- | --- |
| `app/` | The tables, the list of pages, and tests that use the site like a visitor |
| `handlers/` | Accounts, posts, replies, likes and categories |
| `middleware/` | Sessions and the signed-in user |
| `models/` | Users, posts and replies |
| `templates/`, `static/` | HTML, CSS and the like button |
| `cmd/web/`, `web/` | The browser demo |

## The browser demo

`make demo` builds the same Go code to WebAssembly in `dist-demo/`. The pages, the handlers and the SQL are the ones the server uses. Only the database connection differs: `cmd/web/driver.go` connects Go to [sql.js](https://github.com/sql-js/sql.js), which is SQLite built for browsers (MIT licence, included in `web/`). The people and posts in it are invented.
