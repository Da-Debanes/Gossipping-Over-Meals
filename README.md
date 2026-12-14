# Gossiping over Meals
## CVWO Winter Assignment: Gossiping with Go

**By:** Das Debansha

*As of 14/12/2026*
### Decision Log
Includes both decisions implemented and soon to be implemented.

#### Tech stack
- Gin as the web framework: built-in request binding and validation reduce boilerplate and help enforce input rules consistently. It also follows the assignment's advice to prefer a well-maintained library over writing your own implementation.
- PostgreSQL as the database: hosting platforms like Render and Heroku wipe their disks on redeploy, which rules out a file-based database like SQLite for deployment. Using Postgres locally too means development matches production.
- pgx as the Postgres driver: the most actively developed and widely used pure-Go Postgres driver, and it works with Go's standard database/sql interface.
- database/sql (via sql.Open) rather than pgx's native API: it provides a built-in connection pool that's safe to share across concurrent requests, and keeps database code in the standard Go style.

#### Code organisation

- Layered structure (routes → handlers → store): each layer has one job. Routes map URLs to handlers, handlers deal with HTTP requests and responses, and the Store deals with SQL. This roughly follows MVC, with models/ and the Store as the Model, handlers as the Controller, and the React frontend as the View.
- A single Store wrapping the database connection: all SQL lives in one package, so queries are written once and reused, and handlers can't run raw SQL. The connection is a private (lowercase) field, so only the database package can access it.
- One Store split across files by table: one database means one Store, with its methods organised into files like topics.go and posts.go for readability.
- Dependency injection instead of global variables: main opens the database once, builds the Store, and passes it down. Every dependency is visible in function signatures, and nothing is hidden global state.
- internal/ directory: Go convention, ensuring these packages can only be used within this project.

#### Configuration

- Database URL in an environment variable (.env, git-ignored): credentials stay out of the repository, and the same code runs locally and in deployment with only the setting changing. A .env.example documents the required variables.

#### Data model

- Auto-incrementing integer primary keys: IDs carry no meaning and can't collide, unlike IDs derived from timestamps or coordinates.
- Foreign keys instead of repeated data: posts reference a topic_id rather than storing the topic name, so renaming a topic updates everywhere at once.
- Unique usernames and emails: enforced at the database level, so duplicate accounts are impossible even if a frontend check is bypassed.
- Structured restaurant posts: posts store fields like area, rating, maps link and menu link instead of free text, so restaurants can be compared and, later, filtered.
- created_at and updated_at timestamps: support showing post times and marking edited content.
- Passwords stored only as bcrypt hashes (planned): plain-text passwords are never stored or logged, as the assignment requires.
- Index on comments.post_id (planned): loading a post's comments is the most frequent query, and an index makes it fast as the table grows.

#### Permissions

- Users create and manage their own topics: topics store created_by, so only the creator can edit or delete them, enforced on the backend.
- Topics can only be deleted when empty: this prevents one user from wiping out other users' posts. It's enforced by ON DELETE RESTRICT on the foreign key, with the backend returning a clear message.
- Browsing is open to everyone, while creating, editing and deleting require login: visitors can explore restaurants, but every change is tied to an authenticated user.
