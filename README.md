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

## AI Usage
- **Claude (Anthropic):** used for explaining concepts (web architecture, Go, PostgreSQL), discussing design trade-offs, and reviewing code I wrote. All code in this repository was written by me.
- This README was drafted with Claude's help, based on design decisions I made during development