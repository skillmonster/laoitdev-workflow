## Mode: profile (no sub-agent; mechanical checks)

Run once, before showing `AGENTS.md` to the user. Report each as pass or fail:
1. Every `path:` under `repos:` exists (`test -d`).
2. Every `verify:` command comes from a real source: each `make <target>` is a target in that repo's `Makefile`; each `<pm> run <script>` is a key under `scripts` in that repo's `package.json`; a Go command line matches a `go.mod` repo. Name the source for each.
3. No role name appears twice under `repos:` and no two roles share the same `path:`, no role's `path:` is an `ignore:` folder or lies inside one, and `agents:` has no `backend` when there is no backend role.
4. No library versions are stored, and the file is at most 30 lines.
5. Every `conventions:` line has evidence (for a JSON naming rule: the count of `json:"x_y"` versus `json:"xY"` tags in the backend) or the user stated it.
6. If a `Domain:` line is present, its value is `government`, `business` or `mixed`.
7. If a `Sector:` line is present, it is one line of at most 4 words, and the user confirmed it.
8. If a `Database:` line is present, its value is `postgres` or `mysql`, and it matches the backend's driver in `go.mod` when a backend repo exists (`github.com/jackc/pgx` for postgres, `github.com/go-sql-driver/mysql` for mysql).
8b. If a `Response:` line is present, its value is `classic`, `coded` or `external`, and (not for `external`) `python3 <plugin-root>/tools/check-response.py <backend repo>` prints the same one when a backend repo with code exists (a hand-written answer it lists is not a failure of the profile).
8a. If an `Observability:` line is present, its value is exactly `logs`, `logs, metrics` or `logs, metrics, traces`.
9. If a `Design:` line or a `design:` key in a repo entry is present, each path in it exists (`test -d`) and none of them is listed in `ignore:` or lies inside an ignored folder.
10. Every frontend role (a repo whose `package.json` contains `react` or `next`) has a `note:` that starts with `customer app`, `staff back office`, `public self-serve`, `official service` or `mixed:`, before the first `;`. A missing `note:` or any other opening words fails.
10m. Every mobile role (Flutter: a repo whose `pubspec.yaml` depends on `flutter`) has a `note:` that starts with the same words as check 10, and `agents:` lists `mobile` (the `verify:` of a mobile role comes from a `Makefile` target under check 2).
