# Gossiping over Meals

## CVWO Winter Assignment: Gossiping with Go

**By:** Das Debansha

A restaurant-review forum. Topics are cuisines or restaurant types, each post is one person's review of a restaurant, filled in through a structured form, and users discuss each review in the comments.

---

## Who can do what

- **Anyone, even without an account,** can browse topics, posts and comments.
- **Logged-in users** can create topics, posts and comments.
- **Only the creator** of a topic, post or comment can edit or delete it, and this is checked by the backend. This includes topics, and there are no admin powers: the seeded `Admin` account follows the same rules as everyone else.
- **Topics** can only have their description edited, never their name, and can only be deleted while they have no posts, so one user can't wipe out other people's reviews.

This all works in the backend. The register, login and editing pages on the frontend are _planned_.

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

In the `backend/` folder, copy the example file and fill in your own values:

```bash
cp .env.example .env
```

`.env` should contain:

```
DATABASE_URL=postgres://<your-username>@localhost:5432/restaurant_forum?sslmode=disable
FRONTEND_URL=http://localhost:5173
JWT_SECRET=<your-own-secret>
```

With Postgres.app, `<your-username>` is your macOS username and no password is needed. If you are unsure of your details, run `\conninfo` inside `psql`.

`FRONTEND_URL` is the address the frontend runs on. The backend only accepts browser requests from this address (see CORS in the decision log).

`JWT_SECRET` is used to sign login tokens. Generate your own with `openssl rand -hex 32`. Anyone who knows it could log in as any user, so never commit it.

The server won't start if any of the three is missing.

`.env` is git-ignored, so your credentials and secret stay on your machine.

### 3. Create the tables and add sample data

From the `backend/` folder:

```bash
psql -d restaurant_forum -f schema.sql
psql -d restaurant_forum -f seed.sql
```

- `schema.sql` creates the tables. **It drops existing tables first, so it wipes all data each time it runs.** Only use it for a fresh setup.
- `seed.sql` adds a default `Admin` user, a few starter topics with descriptions, three sample posts and two comments on the first post (so listing posts and comments, and deleting a non-empty topic, can be tested). Run it once after `schema.sql`; running it again adds duplicate posts and comments.

To try things as the seeded user, log in as `Admin` with the password `sudoRM-rf`. This is for local use only, since the password is public.

### 4. Run the server

From the `backend/` folder (not from `cmd/api`, or the `.env` file will not be found):

```bash
go run ./cmd/api
```

The server runs at `http://localhost:8000`.

### 5. Try it out

**Accounts**

| Method | Route            | Description                                                                                                 |
| ------ | ---------------- | ----------------------------------------------------------------------------------------------------------- |
| POST   | `/auth/register` | Create an account and return it (never the password). Body: `{"username": "alice", "password": "pizza123"}` |
| POST   | `/auth/login`    | Log in with the same body. Returns `{"token": "...", "user": {...}}`                                        |

Usernames can be up to 80 characters and are unique regardless of casing. Passwords need at least 8 characters and at most 72 bytes.

**Every POST, PUT, PATCH and DELETE below needs a login.** Send the token in a header: `Authorization: Bearer <token>`. Tokens last 24 hours. Every GET is open to everyone. Editing and deleting only work on things you created.

**Topics**

| Method | Route         | Description                                                                                                                   |
| ------ | ------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| GET    | `/topics`     | List all topics, with each creator's username                                                                                 |
| GET    | `/topics/:id` | Get one topic by its ID                                                                                                       |
| POST   | `/topics`     | Create a topic and return it. Body: `{"name": "Japanese", "description": "Sushi, ramen and izakayas"}` (description optional) |
| PATCH  | `/topics/:id` | Update a topic's description and return the updated topic. Body: `{"description": "New description"}`                         |
| DELETE | `/topics/:id` | Delete a topic if it has no posts. Returns 204 No Content on success, 409 if the topic still has posts                        |

**Posts**

| Method | Route               | Description                                                                                                          |
| ------ | ------------------- | -------------------------------------------------------------------------------------------------------------------- |
| GET    | `/topics/:id/posts` | Get a topic and a summary of each post under it, oldest first                                                        |
| GET    | `/posts/:id`        | Get one post in full by its ID                                                                                       |
| POST   | `/posts`            | Create a post and return it. Body: see the fields below                                                              |
| PUT    | `/posts/:id`        | Replace a post's rating, review, area and links, and return the updated post. Any optional field left out is cleared |
| DELETE | `/posts/:id`        | Delete a post. Returns 204 No Content on success                                                                     |

**Comments**

| Method | Route                 | Description                                                                                                            |
| ------ | --------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| GET    | `/posts/:id/comments` | Get a post in full and its comments, oldest first                                                                      |
| POST   | `/comments`           | Create a comment and return it. Body: `{"post": 1, "content": "Agreed!"}`. Content is required, up to 2,000 characters |
| PATCH  | `/comments/:id`       | Edit a comment and return it. Body: `{"content": "New text"}`                                                          |
| DELETE | `/comments/:id`       | Delete a comment. Returns 204 No Content on success                                                                    |

Deleting a post also deletes its comments.

Fields for creating a post. Updating uses the same fields and rules, except that `topic` and `name` can't be changed and are ignored if sent:

| Field       | Required | Rule                                  |
| ----------- | -------- | ------------------------------------- |
| `topic`     | Yes      | ID of an existing topic               |
| `name`      | Yes      | Restaurant name, up to 100 characters |
| `rating`    | Yes      | Whole number from 1 to 5              |
| `review`    | No       | Up to 10,000 characters               |
| `area`      | No       | Up to 80 characters                   |
| `maps_link` | No       | Up to 500 characters                  |
| `menu_link` | No       | Up to 500 characters                  |

Examples. Log in first and save the token, since the commands that change data use it:

```bash
curl -X POST localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "Admin", "password": "sudoRM-rf"}'

TOKEN="paste-the-token-here"

curl localhost:8000/topics

curl localhost:8000/topics/1

curl -X POST localhost:8000/topics \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name": "Japanese", "description": "Sushi, ramen and izakayas"}'

curl -X PATCH localhost:8000/topics/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"description": "Pasta, pizza and regional dishes"}'

curl -X DELETE localhost:8000/topics/2 \
  -H "Authorization: Bearer $TOKEN"

curl localhost:8000/topics/1/posts

curl localhost:8000/posts/1

curl -X POST localhost:8000/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"topic": 1, "name": "Test Trattoria", "rating": 4, "area": "Bugis"}'

curl -X PUT localhost:8000/posts/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"rating": 4, "review": "Still good on a second visit", "area": "Bugis", "maps_link": "", "menu_link": ""}'

curl -X DELETE localhost:8000/posts/2 \
  -H "Authorization: Bearer $TOKEN"

curl localhost:8000/posts/1/comments

curl -X POST localhost:8000/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"post": 1, "content": "Agreed, the arrabiata is great"}'

curl -X PATCH localhost:8000/comments/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"content": "Edited: still great"}'

curl -X DELETE localhost:8000/comments/1 \
  -H "Authorization: Bearer $TOKEN"
```

### Error responses

Every error response has the same shape, with a human-readable message and a fixed code:

```json
{ "error": "Topic not found", "code": "TOPIC_NOT_FOUND" }
```

| Code                   | Status | Meaning                                                                         |
| ---------------------- | ------ | ------------------------------------------------------------------------------- |
| `INVALID_REQUEST`      | 400    | Malformed JSON, or the wrong shape                                              |
| `VALIDATION_FAILED`    | 400    | A field breaks a rule (e.g. empty or too-long name, or a rating outside 1 to 5) |
| `INVALID_ID`           | 400    | Non-numeric ID in the URL, e.g. `/topics/abc`                                   |
| `UNAUTHORIZED`         | 401    | Not logged in, or the token is invalid or has expired                           |
| `INVALID_CREDENTIALS`  | 401    | Wrong username or password                                                      |
| `FORBIDDEN`            | 403    | Not the owner of the topic, post or comment                                     |
| `TOPIC_NOT_FOUND`      | 404    | No topic with that ID, including when creating a post                           |
| `POST_NOT_FOUND`       | 404    | No post with that ID, including when creating a comment                         |
| `COMMENT_NOT_FOUND`    | 404    | No comment with that ID                                                         |
| `TOPIC_ALREADY_EXISTS` | 409    | A topic with that name already exists (case-insensitive)                        |
| `TOPIC_NOT_EMPTY`      | 409    | Topic still has posts, so it can't be deleted                                   |
| `USERNAME_TAKEN`       | 409    | Username already registered (case-insensitive)                                  |
| `INTERNAL_ERROR`       | 500    | Something went wrong on the server                                              |

---

## Setting up the frontend

### Prerequisites

- [Node.js](https://nodejs.org/) 20 or later (includes `npm`)
- The backend running at `http://localhost:8000` (see above)

### Install and run

From the `frontend/` folder:

```bash
npm install
npm run dev
```

Then open `http://localhost:5173`.

### Pages

| URL                 | Page                                                                                                                 |
| ------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `/`                 | List of all topics                                                                                                   |
| `/topics/:id/:slug` | One topic and its posts, e.g. `/topics/1/italian`. The name part is optional and only there to make the URL readable |
| `/posts/:id`        | One post in full, with its comments                                                                                  |

The frontend is styled with [MUI](https://mui.com/), using a custom warm brown and beige theme set in `src/main.tsx`.

---

## Design decisions

The reasoning behind the main technical choices is in [docs/DECISIONS.md](docs/DECISIONS.md).

---

## AI Usage

- **Claude (Anthropic):** used for explaining concepts (web architecture, Go, PostgreSQL, React and TypeScript), discussing design trade-offs, and reviewing code I wrote. All code in this repository was written by me.
- Claude also helped draft this README and `docs/DECISIONS.md`, based on design decisions I made during development, and suggested the curl commands I used to test the API by hand.
