# gator

A command-line RSS aggregator written in Go. Gator lets you register users, subscribe to feeds, scrape posts in the background, and browse articles from the terminal.

## Requirements

- [Go](https://go.dev/dl/) 1.23 or later
- [PostgreSQL](https://www.postgresql.org/download/)
- [Goose](https://github.com/pressly/goose) (for database migrations)
- [sqlc](https://sqlc.dev/) (only needed if you're building from source and regenerating query code)

## Install

From GitHub:

```bash
go install github.com/vahagbyurat/gator@latest
```

This puts the `gator` binary in your Go bin directory (usually `~/go/bin`). Make sure that directory is on your `PATH`.

For local development you can also build from a clone:

```bash
git clone https://github.com/vahagbyurat/gator.git
cd gator
go build -o gator .
```

After building or installing, you run `gator` directly — you don't need the Go toolchain at runtime. Use `go run .` only while developing.

## Database setup

Create a Postgres database:

```bash
createdb gator
```

Run migrations from the project root:

```bash
cd sql/schema
goose postgres "postgres://YOUR_USER:@localhost:5432/gator" up
```

On macOS with a typical Homebrew Postgres install, `YOUR_USER` is often your system username.

## Configuration

Gator reads config from `~/.gatorconfig.json`:

```json
{
  "db_url": "postgres://YOUR_USER:@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

- `db_url` — Postgres connection string (`sslmode=disable` is needed for local dev)
- `current_user_name` — set automatically when you log in or register

## Usage

General form:

```bash
gator <command> [arguments]
```

### User commands

```bash
gator register alice       # create a user and log in
gator login alice            # log in as an existing user
gator users                  # list users (* marks current)
gator reset                  # delete all users (and related data)
```

### Feed commands

```bash
gator addfeed "Boot.dev Blog" "https://www.boot.dev/blog/index.xml"
gator feeds                  # list all feeds in the database
gator follow "https://hnrss.org/newest"
gator unfollow "https://hnrss.org/newest"
gator following              # feeds the current user follows
```

Most feed commands require a logged-in user.

### Aggregator and posts

Run the aggregator in one terminal (Ctrl+C to stop):

```bash
gator agg 1m
```

`agg` takes a duration (`1s`, `30s`, `1m`, etc.) and repeatedly fetches the next feed, saving new posts to the database.

In another terminal, browse saved posts:

```bash
gator browse       # show 2 most recent posts (default)
gator browse 10    # show 10 most recent posts
```

## Project layout

```
.
├── main.go              # CLI entry point
├── handlers.go          # command handlers
├── middleware.go        # logged-in user middleware
├── agg.go               # feed scraping logic
├── rss.go               # RSS fetch and parse
├── internal/config/     # ~/.gatorconfig.json handling
├── internal/database/   # sqlc-generated DB queries
├── sql/schema/          # Goose migrations
└── sql/queries/         # SQL for sqlc
```

## Development

Regenerate database code after changing SQL queries:

```bash
sqlc generate
```

Run without installing:

```bash
go run . login alice
```

## License

MIT
