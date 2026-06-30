# Forum

A lightweight web forum built with Go and SQLite that allows users to register, log in, create posts, and participate in discussions through a simple, responsive interface.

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

* Go
* SQLite

## Running the Project

```bash
go run .
```

Or, if using the Makefile:

```bash
make
```

## Technologies

* Go
* SQLite
* HTML Templates
* CSS
