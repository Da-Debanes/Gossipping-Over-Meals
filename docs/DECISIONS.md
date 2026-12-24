# Architecture Decision Record

_As of 24/12/2026_
Includes both decisions implemented and soon to be implemented (marked _planned_).

### Tech stack

- **Gin as the web framework:** built-in request binding and validation reduce boilerplate and help enforce input rules consistently. It also follows the assignment's advice to prefer a well-maintained library over writing your own implementation.
- **PostgreSQL as the database:** hosting platforms like Render and Heroku wipe their disks on redeploy, which rules out a file-based database like SQLite for deployment. Using Postgres locally too means development matches production.
- **React with TypeScript, set up with Vite:** required by the assignment, and Vite is its recommended build tool. Plain TypeScript was chosen over the React Compiler option, which adds automatic optimisation the app is too small to need and makes it harder to see what the code is doing.
- **MUI for the interface, with one custom theme:** MUI is the component library the assignment recommends, and it gives consistent, accessible pieces (cards, buttons, star ratings, alerts) instead of hand-styled HTML. Colours live in one theme in `main.tsx` (a warm brown and beige to suit a food site), so pages refer to names like `text.secondary` instead of hard-coded colours, and changing the look means editing one place. Small one-off tweaks use MUI's `sx` prop.
- **React Router in declarative mode:** the app only needs to map URLs to pages, and pages already fetch their own data with `useFetch` (built on `useEffect`). The other modes add their own ways of loading data, which would mean learning and maintaining two approaches for the same job.
- **pgx as the Postgres driver:** the most actively developed and widely used pure-Go Postgres driver, and it works with Go's standard database/sql interface.
- **database/sql (via sql.Open) rather than pgx's native API:** it provides a built-in connection pool that's safe to share across concurrent requests, and keeps database code in the standard Go style.

### Code organisation

- **Layered structure (routes → handlers → store):** each layer has one job. Routes map URLs to handlers, handlers deal with HTTP requests and responses, and the Store deals with SQL. This roughly follows MVC, with models/ and the Store as the Model, handlers as the Controller, and the React frontend as the View. Unlike classic MVC, where the server renders HTML pages, this backend is an API that only returns JSON, and the View is a separate frontend app.
- **A single Store wrapping the database connection:** all SQL lives in one package, so queries are written once and reused, and handlers can't run raw SQL. The connection is a private (lowercase) field, so only the database package can access it.
- **One Store split across files by table:** one database means one Store, with its methods organised into files like topics.go and posts.go for readability.
- **Dependency injection instead of global variables:** main opens the database once, builds the Store, and passes it down. Every dependency is visible in function signatures, and nothing is hidden global state.
- **internal/ directory:** Go convention, ensuring these packages can only be used within this project.
- **Separate request structs from models:** models describe the data the API sends out, while request structs describe only what a client may send in. For example, creating a topic only accepts a `name` and `description`; the server sets the creator itself, so clients can't impersonate other users by sending a `created_by` field. Validation rules (like required fields and length limits) live only on request structs, since they describe what users may send, not how data is stored.
- **Shared helpers for repeated patterns:** blocks that were copied across handlers and Store methods were pulled into one place each: `parseID` (turning `:id` into a number, or sending a 400), `checkRowsAffected` (returning a not-found error when an UPDATE or DELETE changed nothing) and `validatePostContent` (the rules shared by creating and editing a post). If one of these rules changes, it changes in one place. Handlers otherwise keep the same explicit shape, so each one reads top to bottom.
- **New structs only for genuinely different data shapes:** rather than one model per feature, a model gains a field when it's the same data with a little more (e.g. a topic's creator name), and a separate struct is created only when the shape truly differs. For example, `PostSimple` (used in a topic's list of posts) leaves out the review and links, while `Post` holds everything for a single post's page.

### Configuration

- **Database URL in an environment variable (.env, git-ignored):** credentials stay out of the repository, and the same code runs locally and in deployment with only the setting changing. A .env.example documents the required variables.
- **A missing .env file is not fatal, but a missing DATABASE_URL is:** in deployment, the hosting platform sets environment variables directly and there is no .env file. The server only refuses to start if `DATABASE_URL` is actually unset.
- **CORS allows only the frontend's address, from an environment variable:** the browser blocks a page on one address (the frontend, `localhost:5173`) from reading data from another (the API, `localhost:8000`) unless the API allows it. Only the address in `FRONTEND_URL` is allowed, rather than every site, so other websites can't use the API from a visitor's browser. Like `DATABASE_URL`, the server refuses to start without it, so a missing setting is caught straight away instead of showing up as a broken frontend.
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
- **Description length capped:** an upper limit of 1000 characters on topic descriptions stops oversized requests. Long-form writing belongs in posts, where reviews can be up to 10,000 characters.
- **Readable topic URLs without a slug column:** topic pages use URLs like `/topics/1/italian`, as Stack Overflow does. The ID finds the topic, and the name part is generated by the frontend from the topic's name, only to make the URL readable. This avoids a new column and backend route, and the edge cases a real slug would bring: "Korean BBQ" and "Korean-BBQ" producing the same slug, or a name with no plain letters (like "中餐") producing an empty one. A missing or wrong name part still finds the right topic. All topic links are built by one function, `topicURL`, so switching to real slugs later would only change that function.
- **Structured restaurant posts:** posts store fields like area, rating, maps link and menu link instead of free text, so restaurants can be compared and, later, filtered.
- **A post is one person's review, so a restaurant can have many posts:** limiting each restaurant to a single post would let one user monopolise it with a bad review. The known limitation is that a popular restaurant, or one persistent user, could flood a topic with posts.
- **A post's restaurant name and topic are permanent:** this follows the same theme as topic names, where identities are fixed and content is editable. Neither field exists in `UpdatePostRequest`, so both are ignored if a client sends them. The trade-off is that fixing a typo in the name means deleting and reposting.
- **Only restaurant name and rating are required in a post:** together they are the minimum that makes a post useful. Area, review, maps link and menu link are optional, and default to an empty string for the same reason as topic descriptions.
- **Ratings are whole numbers from 1 to 5:** checked in `Validate()` for a clear error message, and by a `CHECK` constraint in the database as a safety net.
- **created_at and updated_at timestamps:** support showing post times and marking edited content. PostgreSQL sets `created_at` itself, and clients can't send it, so post dates can't be faked. `updated_at` stays NULL until a post is first edited, so NULL means "never edited". Both use the database's `now()` rather than Go's clock, so the two times can always be compared safely.
- **Passwords stored only as bcrypt hashes:** plain-text passwords are never stored or logged, as the assignment requires. _(planned)_
- **Indexes on the foreign keys that pages look up by:** loading a post's comments (`comments.post_id`) is the most frequent query, and opening a topic lists its posts (`posts.topic_id`). PostgreSQL indexes primary keys automatically but not foreign keys, so these two are added in `schema.sql`. Without them, every lookup reads the whole table.
- **Comments are required and capped at 2,000 characters:** a comment is a reply, not a review, so it gets a smaller limit than a post's review. Content is trimmed before checking, so a comment of only spaces is rejected, and the column has no default, so the database refuses an empty comment too.

### Error handling

- **Each error is handled exactly once:** lower layers (the Store, database setup) return errors wrapped with context, such as `query topics: connection refused`, without logging. The top layer (main or a handler) logs the error and decides what to do. This avoids the same failure being logged several times.
- **Only startup failures stop the server:** `log.Fatal` is used only in main, for problems that make the server unusable (no database URL, database unreachable). Failures in a single request return an error response and the server keeps running.
- **Database errors are translated into the app's own errors:** the Store detects specific PostgreSQL error codes (e.g. a unique violation) and returns named errors such as `ErrDuplicateTopic`. Handlers check for these with `errors.Is`, so they never need to know about PostgreSQL. For example, creating a post under a topic that doesn't exist causes a foreign key violation (`23503`), which becomes `ErrTopicNotFound` and is returned as `404 TOPIC_NOT_FOUND`. The Store uses `errors.As` to inspect PostgreSQL error codes; handlers only ever see the app's own errors.
- **Consistent error responses with fixed codes:** every error is sent through one helper as `{"error": message, "code": CODE}`. Messages are written in sentence case from the user's point of view and may change freely; codes are a fixed contract the frontend relies on, so they are never renamed once used. All codes are defined as constants in one file (`handlers/errors.go`), with a typed `ErrorCode` so random strings can't be passed by mistake.
- **Internal errors follow Go conventions:** lowercase, no trailing punctuation, and wrapped as `action: cause` (e.g. `get topic by id: connection refused`), so logs read as a trail of where a failure happened.
- **Status codes reflect who caused the error:** 400 for invalid input (including non-numeric IDs in the URL), 404 for missing resources, 409 for conflicts with existing data (e.g. a duplicate topic name), and 500 for server-side failures.
- **Generic error messages to clients:** the full error is logged on the server, but clients only receive a short message like `failed to load topics`, so internal details like table names are never exposed.
- **Empty results are not errors:** a list with no items returns 200 with `[]`, not `null` or an error.

### Frontend

- **Every page handles loading, errors and empty results:** each page shows a loading spinner while waiting, a friendly message if the request fails, and an empty-state message (like "No topics yet") instead of a blank page. The full error goes to the browser console for debugging, the same way the backend logs details but sends clients a short message.
- **Not found is shown differently from other failures:** pages check the backend's error code, not just the status number. `TOPIC_NOT_FOUND` / `POST_NOT_FOUND`, or `INVALID_ID` for an ID that isn't a number, says the item doesn't exist, since trying again won't help. Codes say exactly what was missing, while a 404 only says something was. Any other failure, including the server being unreachable, says to try again later.
- **Reading pages choose their own wording, while forms will show the backend's message:** on a reading page the frontend knows what fits best. On forms, only the backend knows exactly which rule was broken, and its messages are already written for users, so they are shown as they are. _(forms: planned)_
- **One shared way to fetch data:** once three pages repeated the same fetch, loading and error logic, it moved into `api.ts`. `apiFetch` sends the request and, when the server replies with an error, reads its error JSON and throws an `APIError` carrying the status, code and message, so every page reads errors the same way. If the reply isn't JSON, it falls back to a generic message instead of crashing. `useFetch` wraps it for pages: it returns `data`, `loading` and `err`, fetches again when the path changes, and resets all three at the start of each fetch so an old error can't stick to a new page.
- **The site title lives in a shared app bar:** the title and app bar are defined once in `App.tsx`, around the routes, instead of being repeated on every page. The title links back to the topic list.
- **Dates are kept as strings in TypeScript types:** Go sends times as text, and `response.json()` doesn't turn them back into dates, so the types say `string` rather than claiming they are `Date`s. They are converted only when shown.

### Validation

- **The backend never trusts the frontend:** anyone can send requests directly (e.g. with curl), bypassing the frontend entirely. Frontend validation exists for quick user feedback, but every rule is enforced on the backend.
- **Validation order: bind → trim → validate → database:** binding only catches malformed JSON (`INVALID_REQUEST`). Each request struct's `Validate()` method then trims the text fields and checks the trimmed values, returning a user-friendly error (`VALIDATION_FAILED`). Cheap checks run first, and the database is only touched once input is known to be valid.
- **Length limits as named constants, not magic numbers:** limits like the maximum topic name and description lengths are named constants used by `Validate()`, rather than numbers inside struct tags (Go can't use constants in tags). Lengths are counted in characters with `utf8.RuneCountInString`, matching PostgreSQL's `varchar`, rather than in bytes. The name limit also exists in `schema.sql` as `varchar(80)`, so both places carry a comment to keep them in sync.
- **Handler validation first, database constraints as a safety net:** handlers reject bad input (missing or too-long names) with clear 400 messages, while database constraints (NOT NULL, unique indexes, foreign keys) catch anything that slips through.

### API design

- **Create and update return the full resource:** POST returns 201 Created and PATCH and PUT return 200 OK, all with the complete topic or post as saved. The frontend can update the screen immediately without a second request, and always displays what the server actually stored (e.g. trimmed text and the joined creator name), not its own copy. For each resource, fetching one, creating and updating all return the same shape.
- **No server-side redirects:** the backend only returns data, and the frontend decides where to navigate afterwards (e.g. to the new topic's page, using the ID in the response). Redirects are avoided since this is a JSON API rather than a server-rendered site.
- **`GET /topics/:id/posts` returns the topic and its posts together:** the topic page needs both, so the frontend only makes one request. Loading the topic first also separates a missing topic (404) from a topic with no posts yet (200 with an empty list).
- **Posts are created at `POST /posts`, with the topic ID in the body:** the topic is treated as one of the post's fields and is validated alongside the others. Comments follow the same pattern: `POST /comments` with the post ID in the body, and `GET /posts/:id/comments` returns the post and its comments together, just like the topic page.
- **PATCH for editing comments:** like a topic's description, a comment's content is its only editable field, so an edit only ever changes that one field.
- **PATCH rather than PUT for editing topics:** only the description changes while the name and creator stay untouched, which is a partial update of the topic. PUT would mean replacing the whole topic.
- **PUT rather than PATCH for editing posts:** the edit form will be prefilled with the post's current values and send every editable field, so each update is a full replacement. This avoids having to tell "field not sent" apart from "field cleared", which a partial update would need pointers for. The trade-off is that a client leaving out an optional field clears it. A missing rating is rejected by `Validate()`.
- **PATCH on a missing ID returns 404 rather than creating a topic:** clients can't choose IDs (PostgreSQL generates them), a description alone isn't a complete topic, and silently creating something at a mistyped ID would hide mistakes.
- **DELETE returns 204 No Content:** once a topic, post or comment is deleted there is nothing left to return, so the response has no body.
- **Fetch first, then update or delete:** PATCH, PUT and DELETE first load the topic, post or comment (404 if missing), then make the change. This order leaves a clear slot for the ownership check (403) once authentication exists. The Store also checks that the UPDATE or DELETE affected a row, as a safety net if it was deleted in between.
- **Deleting a post deletes its comments too, for now:** comments point to their post with `ON DELETE CASCADE`, so the database removes them in the same step. Unlike topics, a post is a single review, so less is lost. A later improvement could keep the comments and show the post's review and author as [deleted], like Reddit, since other people wrote those comments. _(planned)_

### Permissions

- **Users create and manage their own topics:** topics store created_by, so only the creator can edit a topic's description or delete it, enforced on the backend.
- **Topics can only be deleted when empty:** this prevents one user from wiping out other users' posts. It's enforced by the database itself, via `ON DELETE RESTRICT` on the posts table's foreign key to topics, rather than by counting posts in Go first. This keeps the delete to a single plain query, and the rule holds even if another code path forgets to check. PostgreSQL rejects the delete with a restrict violation (`23001`), which the Store translates into `ErrTopicNotEmpty` and the handler returns as `409 TOPIC_NOT_EMPTY`. Because a blocked delete is an error rather than "0 rows deleted", "not empty" and "not found" can never be confused.
- **Browsing is open to everyone, while creating, editing and deleting require login:** visitors can explore restaurants, but every change is tied to an authenticated user.

---
