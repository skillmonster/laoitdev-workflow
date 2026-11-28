---
name: backend-file-upload
description: >-
  Implement file/attachment upload and delete endpoints for a Go + Fiber backend backed by S3 or an
  S3-compatible bucket (MinIO, R2, Spaces) — multipart handling, size/type whitelist validation,
  collision-proof key generation, content-type detection, public/URL building, and returning file
  metadata to the caller. Use this whenever you add, extend, or review any "accept a file" feature —
  "upload an avatar", "attach a PDF to the record", "store the document in S3", "handle a
  multipart/form-data file", "delete an uploaded file", "generate the file URL" — even if the user
  only says "file upload", names S3/MinIO/bucket, or doesn't mention the backend layer. Builds on
  backend-standard (layering), backend-error-validation (status codes + typed errors),
  backend-logging (who logs what), and backend-request-response (DTOs + response helpers).
---

# Backend File Upload (S3)

## Fiber version

Handler samples are the Fiber **v2** shape (`*fiber.Ctx`). `c.FormFile` is unchanged on v3. `backend-standard` selects `references/v2.md` or `references/v3.md` from `go.mod`. Read that file before copying a sample. On v3, change `*fiber.Ctx` to `fiber.Ctx` and the import to `github.com/gofiber/fiber/v3`. Do not read the other Fiber reference.

Accept a file over `multipart/form-data`, validate it, store it in S3 (or an S3-compatible bucket),
and return metadata (key, URL, size, content type) the caller can persist on its own record. Two
operations: **upload** and **delete**. This skill composes the suite's rules rather than repeating
them:

- **backend-standard** — the handler → service → external-client layering these steps follow
- **backend-error-validation** — typed errors, status mapping (422/400/500), keeping internals out of responses
- **backend-logging** — who logs at what level (handler + service; the S3 client stays logger-light)
- **backend-request-response** — the multipart DTO and the `utils.FlatSuccess*` response helpers

Full, copy-adaptable code is in `references/examples.md`.

## The flow

**Upload** — Handler binds the form to a DTO and validates it → Service enforces file rules (size,
type), opens the file, calls the S3 client, assembles metadata → S3 client writes the object under
a collision-proof key and returns key + URL.

**Delete** — Handler takes the S3 key → Service guards the empty key → S3 client removes the object.

The S3 client sits where a repository would: it does I/O only and returns errors; the service
classifies and logs them. That single rule is what keeps an upload failure from being logged twice.

## Constraints (defaults — tune per app)

- **Allowed types**: PDF, DOC(X), XLS(X), PNG, JPG/JPEG — a **whitelist**, because accepting
  arbitrary types is a security risk (executables, HTML/SVG with script).
- **Max size**: 10 MB (`10 * 1024 * 1024`), checked *before* the object is streamed.
- **Object key**: `assets/{module}/{subfolder}/{uuid}_{filename}`. The UUID prefix is the point —
  using the raw filename as the key lets two users' `report.pdf` overwrite each other.

## Validation & status codes

Tag-driven checks run in the handler via `utils.ValidateRequest` (→ **422** with field errors).
Content checks that can't be a struct tag (size, extension) run in the service and return a typed
`BusinessError` (→ **400**). Same mapping as every other endpoint, so clients treat uploads no
differently.

| Rule | Where | Result |
|---|---|---|
| `file` present · `document_type` present · `module` in allowed set | handler (tags) | **422** |
| Size ≤ 10 MB | service | **400** `BusinessError` |
| Extension in whitelist | service | **400** `BusinessError` |
| S3 key non-empty (delete) | service | **400** `BusinessError` |
| File open / S3 put / S3 delete failed | service | **500** `InternalError` |

## Never leak the raw error

The failure path is the easy place to leak internals: an S3 or filesystem error names your bucket,
region, and key layout. Log the full error **server-side** at `Error`, and return a **generic typed
error** to the handler — never `err.Error()` in the response, never a `%w`-wrapped error that
reaches the client. The handler calls `utils.HandleError` once and does **not** re-log (the service
already did). This is the same boundary as backend-error-validation and backend-logging.

## Security checklist

- [ ] Whitelist extensions (never a blacklist); check size before streaming
- [ ] UUID-prefixed key so filenames can't collide or overwrite
- [ ] `defer file.Close()` right after `Open()` — otherwise the handle leaks
- [ ] Detect and set Content-Type so browsers render instead of guessing
- [ ] Reconsider `ACL: public-read` — set it only for genuinely public assets; for private files
      drop the ACL and hand out **presigned URLs** instead
- [ ] Never log file bytes or the S3 credentials; log filename + key + size only
- [ ] Return typed errors; keep bucket/region/path out of client responses

## Reference

**Code**: `references/examples.md` — full handler, service, S3 client, models, and routes.
