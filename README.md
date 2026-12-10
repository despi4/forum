# Forum

A Go forum with SQLite, server-rendered HTML, JSON endpoints and session authentication.

## Run locally

Go 1.26.1 and a C compiler are required (`go-sqlite3` uses CGO).
Run commands from the repository root so templates and migrations can be found:

```sh
go run ./cmd/forum
# or
make run
```

Open http://localhost:8080. Configuration in `.env` is optional; copy
`env-example.txt` to `.env` to change `PORT` or `DB_DSN`. Without configuration,
the server uses port 8080 and `./data/forum.db`. Migrations run automatically,
including the initial General, Technology and Questions categories.

Sessions expire after 24 hours. The server cleans expired and idle sessions on
startup and hourly, and shuts down gracefully on SIGINT or SIGTERM.

## Features

- Guests can read posts and comments, search titles and content, and filter by category or author.
- Registered users can create and edit their posts and comments, react, and manage their profile and password.
- Administrators can edit or delete any post or comment and manage categories at `/admin/categories`.
- Clicking the same reaction removes it; clicking the opposite reaction switches it.
- Deleting an account removes its sessions and content. Deleting a category removes its posts and comments.

Registration always creates a regular user. To grant administrator access to an
existing account, run this against the configured database (replace the username):

```sh
sqlite3 data/forum.db "UPDATE users SET role = 'admin' WHERE username = 'your_username';"
```

## API documentation

OpenAPI 3.1.0: [docs/openapi.json](docs/openapi.json).
After starting the server, open [Swagger UI](http://localhost:8080/docs) or
[download the specification](http://localhost:8080/openapi.json).
Swagger UI loads its JS/CSS from a pinned CDN version and uses the current
server's session cookie. Log in through `POST /auth/login` in the UI before
trying protected operations.

See [docs/README.md](docs/README.md) for curl examples, cookie authentication,
request validation, permissions and response formats. The specification covers
JSON actions and HTML page routes, including their different error formats.

## HTTP endpoints

Mutation endpoints accept `Content-Type: application/json` and use the
`session_id` cookie created by registration or login. User IDs and roles are
resolved from the session. Regular users can only modify their own content.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/`, `/home` | Home; `search`, `category`, `author`, `sort`, `limit`, `offset` filters |
| GET / POST | `/auth/register`, `/auth/login` | Authentication pages / JSON actions |
| POST | `/auth/logout` | End current session |
| GET / PUT / DELETE | `/profile` | Profile page / update / delete account |
| PUT | `/profile/change-password` | Change password and invalidate previous sessions |
| GET | `/post` | Create post page |
| POST | `/posts` | Create post |
| GET | `/post/{id}` | Post with paginated comments (`limit`, `offset`) |
| PUT / DELETE | `/posts/{id}` | Update / delete post |
| POST | `/posts/{id}/comments` | Create comment |
| PUT / DELETE | `/comments/{id}` | Update / delete comment |
| POST | `/posts/{id}/reaction`, `/comments/{id}/reaction` | Toggle or remove reaction |
| GET | `/categories` | Category JSON list; optional `search` |
| GET | `/admin/categories` | Administrator category management page |
| POST | `/categories` | Create category (administrator) |
| PUT / DELETE | `/categories/{id}` | Update / delete category (administrator) |

Post creation body: `{"title":"A new topic","content":"A longer body of text","categoryID":"<uuid>"}`.
Post updates accept any subset of these fields. Comments accept `{"content":"A longer comment"}`.
Reactions accept `{"type":1}` (like), `{"type":-1}` (dislike), or `{"type":0}` (remove).
Profile updates accept `username`, `email`, and `visibility` (`public` or `private`).
Visibility is stored as a profile preference; posts and comments remain public.
Password changes accept `oldPassword` and `newPassword`.

Pagination defaults to 10 entries; `limit` accepts 1–50 and `offset` accepts
0–1,000,000. Post `sort` accepts `created_desc` (default) or `created_asc`.

## Checks

```sh
go test ./...
go vet ./...
# or
make test
```

Integration tests use temporary SQLite databases with real migrations, services,
HTTP routing and templates. They cover content CRUD, permissions, reaction toggles,
filters and pagination, profile changes, session invalidation and cascade deletion.
