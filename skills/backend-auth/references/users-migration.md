# Migration of the `users` table

The starter's `001_init.sql` already creates `users` (`username`, `email`, `full_name`, `status`, `deleted_at`), so the auth task writes `migrations/002_users.sql` with `ALTER TABLE`. A `CREATE TABLE IF NOT EXISTS users` would do nothing and leave the columns out. Roles are those of the plan. `review: yes`, `probe: yes`.

## Own login: JWT and session

The default and the seed hold a well-formed bcrypt string that no password matches. It costs a full comparison, so login takes as long as for any other account. Never put a real hash or password in a migration.

```sql
-- MySQL
ALTER TABLE users
    ADD COLUMN password_hash VARCHAR(100) NOT NULL DEFAULT '$2a$10$.....................................................',
    ADD COLUMN role ENUM('admin', 'user') NOT NULL DEFAULT 'user';
ALTER TABLE users ALTER COLUMN password_hash DROP DEFAULT; -- it was for rows that existed already

INSERT INTO users (username, email, full_name, role, password_hash)
VALUES ('admin', 'admin@example.test', 'Administrator', 'admin', '$2a$10$.....................................................');
```

```sql
-- Postgres (BEGIN; ... COMMIT; around it, as backend-postgres says)
ALTER TABLE users ADD COLUMN password_hash TEXT NOT NULL DEFAULT '$2a$10$.....................................................';
ALTER TABLE users ALTER COLUMN password_hash DROP DEFAULT; -- it was for rows that existed already
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'user' CONSTRAINT ck_users_role CHECK (role IN ('admin', 'user'));

INSERT INTO users (username, email, full_name, role, password_hash)
VALUES ('admin', 'admin@example.test', 'Administrator', 'admin', '$2a$10$.....................................................');
```

The `INSERT` is the first user. Leave it out when the plan does not say who that is, and take username, e-mail and name from the plan. The person who runs the project sets the password on each environment, by hand: `htpasswd -nBC 10 admin` asks for it and prints `admin:<hash>`; then `UPDATE users SET password_hash = '<hash>' WHERE username = 'admin'`. Until then nobody can sign in: say so under `Open questions`.

## OIDC

The IdP owns the password. The table must still be empty, because `subject` has no default. The first user is an `INSERT` with their `sub` from the IdP; when the plan has none, it is an open question.

```sql
-- MySQL
ALTER TABLE users
    ADD COLUMN subject VARCHAR(255) NOT NULL,
    ADD COLUMN role ENUM('admin', 'user') NOT NULL DEFAULT 'user',
    ADD UNIQUE KEY uq_users_subject (subject);
```

```sql
-- Postgres (BEGIN; ... COMMIT; around it, as backend-postgres says)
ALTER TABLE users ADD COLUMN subject TEXT NOT NULL CHECK (char_length(subject) <= 255);
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'user' CONSTRAINT ck_users_role CHECK (role IN ('admin', 'user'));
CREATE UNIQUE INDEX uq_users_subject ON users (subject) WHERE deleted_at IS NULL;
```
