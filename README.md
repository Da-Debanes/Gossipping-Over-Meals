# Gossiping over Meals
## CVWO Winter Assignment: Gossiping with Go

**By:** Das Debansha

A restaurant-review forum. Topics are cuisines or restaurant types, posts are individual restaurants filled in through a structured form, and users discuss each restaurant in the comments.

---

## Setting up the backend

### Prerequisites
- [Go](https://go.dev/dl/) 1.27 or later
- [PostgreSQL](https://www.postgresql.org/download/) (on macOS, [Postgres.app](https://postgresapp.com/) is the simplest option)

### 1. Create the database
Make sure your PostgreSQL server is running, then open `psql` and run:

```sql
CREATE DATABASE restaurant_forum;
```

### 2. Configure environment variables
In the `backend/` folder, copy the example file and fill in your own connection details:

```bash
cp .env.example .env
```

`.env` should contain:

```
DATABASE_URL=postgres://<your-username>@localhost:5432/restaurant_forum?sslmode=disable
```

With Postgres.app, `<your-username>` is your macOS username and no password is needed. If you are unsure of your details, run `\conninfo` inside `psql`.

`.env` is git-ignored, so your credentials stay on your machine.

### 3. Create the tables and add sample data
From the `backend/` folder:

```bash
psql -d restaurant_forum -f schema.sql
psql -d restaurant_forum -f seed.sql
```

- `schema.sql` creates the tables. **It drops existing tables first, so it wipes all data each time it runs.** Only use it for a fresh setup.
- `seed.sql` adds a default `Admin` user, a few starter topics with descriptions, and a sample post (so deleting a non-empty topic can be tested). Run it once after `schema.sql`; running it again adds a duplicate sample post.

### 4. Run the server
From the `backend/` folder (not from `cmd/api`, or the `.env` file will not be found):

```bash
go run ./cmd/api
```

The server runs at `http://localhost:8000`.

### 5. Try it out

| Method | Route | Description |
|---|---|---|
| GET | `/topics` | List all topics, with each creator's username |
| GET | `/topics/:id` | Get one topic by its ID |
| POST | `/topics` | Create a topic and return it. Body: `{"name": "Japanese", "description": "Sushi, ramen and izakayas"}` (description optional) |
| PATCH | `/topics/:id` | Update a topic's description and return the updated topic. Body: `{"description": "New description"}` |
| DELETE | `/topics/:id` | Delete a topic if it has no posts. Returns 204 No Content on success, 409 if the topic still has posts |

Example:

```bash
curl localhost:8000/topics

curl localhost:8000/topics/1

curl -X POST localhost:8000/topics \
  -H "Content-Type: application/json" \
  -d '{"name": "Japanese", "description": "Sushi, ramen and izakayas"}'

curl -X PATCH localhost:8000/topics/1 \
  -H "Content-Type: application/json" \
  -d '{"description": "Pasta, pizza and regional dishes"}'

curl -X DELETE localhost:8000/topics/2
```

### Error responses
Every error response has the same shape, with a human-readable message and a fixed code:

```json
{"error": "Topic not found", "code": "TOPIC_NOT_FOUND"}
```

| Code | Status | Meaning |
|---|---|---|
| `INVALID_REQUEST` | 400 | Malformed JSON, or the wrong shape |
| `VALIDATION_FAILED` | 400 | A field breaks a rule (e.g. empty or too-long name) |
| `INVALID_ID` | 400 | Non-numeric ID in the URL, e.g. `/topics/abc` |
| `UNAUTHORIZED` | 401 | Not logged in *(planned)* |
| `INVALID_CREDENTIALS` | 401 | Wrong username or password *(planned)* |
| `FORBIDDEN` | 403 | Not the owner of the topic, post or comment *(planned)* |
| `TOPIC_NOT_FOUND` | 404 | No topic with that ID |
| `POST_NOT_FOUND` | 404 | No post with that ID *(planned)* |
| `COMMENT_NOT_FOUND` | 404 | No comment with that ID *(planned)* |
| `TOPIC_ALREADY_EXISTS` | 409 | A topic with that name already exists (case-insensitive) |
| `TOPIC_NOT_EMPTY` | 409 | Topic still has posts, so it can't be deleted |
| `USERNAME_TAKEN` | 409 | Username already registered *(planned)* |
| `INTERNAL_ERROR` | 500 | Something went wrong on the server |

---

*As of 16/12/2026 (updated after PATCH)*
## Decision Log
Includes both decisions implemented and soon to be implemented (marked *planned*).

### Tech stack
- **Gin as the web framework:** built-in request binding and validation reduce boilerplate and help enforce input rules consistently. It also follows the assignment's advice to prefer a well-maintained library over writing your own implementation.
- **PostgreSQL as the database:** hosting platforms like Render and Heroku wipe their disks on redeploy, which rules out a file-based database like SQLite for deployment. Using Postgres locally too means development matches production.
- **pgx as the Postgres driver:** the most actively developed and widely used pure-Go Postgres driver, and it works with Go's standard database/sql interface.
- **database/sql (via sql.Open) rather than pgx's native API:** it provides a built-in connection pool that's safe to share across concurrent requests, and keeps database code in the standard Go style.

### Code organisation
- **Layered structure (routes → handlers → store):** each layer has one job. Routes map URLs to handlers, handlers deal with HTTP requests and responses, and the Store deals with SQL. This roughly follows MVC, with models/ and the Store as the Model, handlers as the Controller, and the React frontend as the View. Unlike classic MVC, where the server renders HTML pages, this backend is an API that only returns JSON, and the View is a separate frontend app.
- **A single Store wrapping the database connection:** all SQL lives in one package, so queries are written once and reused, and handlers can't run raw SQL. The connection is a private (lowercase) field, so only the database package can access it.
- **One Store split across files by table:** one database means one Store, with its methods organised into files like topics.go and posts.go for readability.
- **Dependency injection instead of global variables:** main opens the database once, builds the Store, and passes it down. Every dependency is visible in function signatures, and nothing is hidden global state.
- **internal/ directory:** Go convention, ensuring these packages can only be used within this project.
- **Separate request structs from models:** models describe the data the API sends out, while request structs describe only what a client may send in. For example, creating a topic only accepts a `name` and `description`; the server sets the creator itself, so clients can't impersonate other users by sending a `created_by` field. Validation rules (like required fields and length limits) live only on request structs, since they describe what users may send, not how data is stored.
- **New structs only for genuinely different data shapes:** rather than one model per feature, a model gains a field when it's the same data with a little more (e.g. a topic's creator name), and a separate struct is created only when the shape truly differs.

### Configuration
- **Database URL in an environment variable (.env, git-ignored):** credentials stay out of the repository, and the same code runs locally and in deployment with only the setting changing. A .env.example documents the required variables.
- **A missing .env file is not fatal, but a missing DATABASE_URL is:** in deployment, the hosting platform sets environment variables directly and there is no .env file. The server only refuses to start if `DATABASE_URL` is actually unset.
- **Trusted proxies disabled:** Gin trusts all proxies by default, which would let clients fake their IP address. This is set to trust none locally, and will be configured for the hosting platform's proxy on deployment.

### Database setup
- **schema.sql and seed.sql kept separate:** schema.sql defines structure only, while seed.sql holds sample data, so tables can be set up empty or with starter data.
- **schema.sql is re-runnable:** it drops tables in reverse dependency order before recreating them, for a clean reset during development.

### Data model
- **Auto-incrementing integer primary keys:** IDs carry no meaning and can't collide, unlike IDs derived from timestamps or coordinates.
- **Foreign keys instead of repeated data:** posts reference a topic_id rather than storing the topic name, so each piece of data lives in exactly one place.
- **Creator names fetched with a JOIN:** topics store only the creator's user ID, and the username is joined in when reading. This avoids duplicating usernames across tables, and the `creator_name` field is read-only, never accepted from clients.
- **Case-insensitive unique topic names:** "Korean BBQ" and "korean bbq" count as the same topic, enforced by a unique index on `LOWER(name)`, while the original casing is preserved for display (so acronyms like BBQ stay intact). Names are trimmed of surrounding spaces before saving, and names that are empty after trimming are rejected.
- **Case-insensitive unique usernames:** prevents confusingly similar accounts like "Admin" and "admin", using the same `LOWER()` unique index approach.
- **varchar(80) for names:** doubles as a length limit at the database level.
- **Topic names are permanent; descriptions are editable:** the forum's theme is that identities are fixed while content can change, just as a restaurant's location stays put while reviews come and go. Like Reddit's subreddits, a topic's name can never be changed after creation, so topic URLs never break. Instead, each topic has an editable description, which covers the "update" part of CRUD for topics. A typo in a name can be fixed by deleting and recreating the topic while it is still empty.
- **Descriptions default to an empty string, not NULL:** `NOT NULL DEFAULT ''` means "no description" is simply empty text. This avoids NULL handling in Go (where a plain string can't be null), and the frontend just hides empty descriptions.
- **Description length capped:** an upper limit of 1000 characters on topic descriptions stops oversized requests, since the `TEXT` column itself has no limit. Long-form writing belongs in posts, which get a larger limit.
- **Readable topic URLs via slugs:** since names never change, each topic will get a permanent URL-safe slug generated from its name (e.g. "Korean BBQ" becomes `korean-bbq`) for frontend URLs like `/topics/korean-bbq`. Integer IDs remain the primary key internally. *(planned)*
- **Structured restaurant posts:** posts store fields like area, rating, maps link and menu link instead of free text, so restaurants can be compared and, later, filtered.
- **created_at and updated_at timestamps:** support showing post times and marking edited content. *(planned)*
- **Passwords stored only as bcrypt hashes:** plain-text passwords are never stored or logged, as the assignment requires. *(planned)*
- **Index on comments.post_id:** loading a post's comments is the most frequent query, and an index makes it fast as the table grows. *(planned)*

### Error handling
- **Each error is handled exactly once:** lower layers (the Store, database setup) return errors wrapped with context, such as `query topics: connection refused`, without logging. The top layer (main or a handler) logs the error and decides what to do. This avoids the same failure being logged several times.
- **Only startup failures stop the server:** `log.Fatal` is used only in main, for problems that make the server unusable (no database URL, database unreachable). Failures in a single request return an error response and the server keeps running.
- **Database errors are translated into the app's own errors:** the Store detects specific PostgreSQL error codes (e.g. a unique violation) and returns named errors such as `ErrDuplicateTopic`. Handlers check for these with `errors.Is`, so they never need to know about PostgreSQL. The Store uses `errors.As` to inspect PostgreSQL error codes; handlers only ever see the app's own errors.
- **Consistent error responses with fixed codes:** every error is sent through one helper as `{"error": message, "code": CODE}`. Messages are written in sentence case from the user's point of view and may change freely; codes are a fixed contract the frontend relies on, so they are never renamed once used. All codes are defined as constants in one file (`handlers/errors.go`), with a typed `ErrorCode` so random strings can't be passed by mistake.
- **Internal errors follow Go conventions:** lowercase, no trailing punctuation, and wrapped as `action: cause` (e.g. `get topic by id: connection refused`), so logs read as a trail of where a failure happened.
- **Status codes reflect who caused the error:** 400 for invalid input (including non-numeric IDs in the URL), 404 for missing resources, 409 for conflicts with existing data (e.g. a duplicate topic name), and 500 for server-side failures.
- **Generic error messages to clients:** the full error is logged on the server, but clients only receive a short message like `failed to load topics`, so internal details like table names are never exposed.
- **Empty results are not errors:** a list with no items returns 200 with `[]`, not `null` or an error.

### Validation
- **The backend never trusts the frontend:** anyone can send requests directly (e.g. with curl), bypassing the frontend entirely. Frontend validation exists for quick user feedback, but every rule is enforced on the backend.
- **Validation order: bind → trim → validate → database:** binding only catches malformed JSON (`INVALID_REQUEST`). Fields are then trimmed, and each request struct's `Validate()` method checks the trimmed values, returning a user-friendly error (`VALIDATION_FAILED`). Cheap checks run first, and the database is only touched once input is known to be valid.
- **Length limits as named constants, not magic numbers:** limits like the maximum topic name and description lengths are named constants used by `Validate()`, rather than numbers inside struct tags (Go can't use constants in tags). Lengths are counted in characters with `utf8.RuneCountInString`, matching PostgreSQL's `varchar`, rather than in bytes. The name limit also exists in `schema.sql` as `varchar(80)`, so both places carry a comment to keep them in sync.
- **Handler validation first, database constraints as a safety net:** handlers reject bad input (missing or too-long names) with clear 400 messages, while database constraints (NOT NULL, unique indexes, foreign keys) catch anything that slips through.

### API design
- **Create and update return the full resource:** POST returns 201 Created and PATCH returns 200 OK, both with the complete topic as saved. The frontend can update the screen immediately without a second request, and always displays what the server actually stored (e.g. trimmed text and the joined creator name), not its own copy. GET, POST and PATCH all return the same Topic shape.
- **No server-side redirects:** the backend only returns data, and the frontend decides where to navigate afterwards (e.g. to the new topic's page, using the ID in the response). Redirects are avoided since this is a JSON API rather than a server-rendered site.
- **PATCH rather than PUT for editing topics:** only the description changes while the name and creator stay untouched, which is a partial update of the topic. PUT would mean replacing the whole topic.
- **PATCH on a missing ID returns 404 rather than creating a topic:** clients can't choose IDs (PostgreSQL generates them), a description alone isn't a complete topic, and silently creating something at a mistyped ID would hide mistakes.
- **DELETE returns 204 No Content:** once a topic is deleted there is nothing left to return, so the response has no body.
- **Fetch first, then update or delete:** PATCH and DELETE first load the topic (404 if missing), then make the change. This order leaves a clear slot for the ownership check (403) once authentication exists. The Store also checks that the UPDATE or DELETE affected a row, as a safety net if the topic was deleted in between.

### Permissions
- **Users create and manage their own topics:** topics store created_by, so only the creator can edit a topic's description or delete it, enforced on the backend.
- **Topics can only be deleted when empty:** this prevents one user from wiping out other users' posts. It's enforced by the database itself, via `ON DELETE RESTRICT` on the posts table's foreign key to topics, rather than by counting posts in Go first. This keeps the delete to a single plain query, and the rule holds even if another code path forgets to check. PostgreSQL rejects the delete with a restrict violation (`23001`), which the Store translates into `ErrTopicNotEmpty` and the handler returns as `409 TOPIC_NOT_EMPTY`. Because a blocked delete is an error rather than "0 rows deleted", "not empty" and "not found" can never be confused.
- **Browsing is open to everyone, while creating, editing and deleting require login:** visitors can explore restaurants, but every change is tied to an authenticated user.

---

## AI Usage
- **Claude (Anthropic):** used for explaining concepts (web architecture, Go, PostgreSQL), discussing design trade-offs, and reviewing code I wrote. All code in this repository was written by me.
- This README was drafted with Claude's help, based on design decisions I made during development