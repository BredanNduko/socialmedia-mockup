# Forum

A simple web forum built with Go, SQLite, HTML templates, and CSS.

## Project Structure

```text
forum/
├── database/
│   ├── db.go
│   └── forum.db
├── models/
│   └── user.go
├── static/
│   └── style.css
├── templates/
│   ├── 404.html
│   ├── base.html
│   ├── create_post.html
│   ├── home.html
│   ├── login.html
│   ├── post.html
│   ├── register.html
│   └── templates.go
├── go.mod
├── go.sum
├── main.go
└── Makefile
```

## Requirements

- Go 1.22+ (or your project version)
- SQLite

## Running the Project

```bash
git clone <repository-url>
cd forum
go run .
```

Or, if using the Makefile:

```bash
make
```

## Technologies

- Go
- SQLite
- HTML Templates
- CSS