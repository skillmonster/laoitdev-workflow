---
name: frontend-i18n
description: >-
  Translation and i18n rules for this project's frontends: react-i18next on TanStack Start and on existing React SPAs (Vite), next-intl on Next.js App Router. Use it whenever writing any user-visible string, a form with validation messages, API or business error text, adding or renaming translation keys, or a sentence that holds a link, bold text or a number. Also when the user says "translate this", "don't hardcode this string", "why is my key showing instead of the text", or mentions Trans, t.rich, useTranslations, getTranslations, locale switching or plurals. Read it before typing an English string into a component: retrofitting translations means touching every file again.
---

# Translation & i18n

Every user-visible string — labels, placeholders, buttons, validation messages, snackbars, table headers, dialog copy, error text — goes through a translation function. Hardcoding English (or Lao) into a component is the one thing that reliably makes this codebase untranslatable later, because the strings scatter across hundreds of files and nobody finds them all.

This skill owns the **rules**, which are the same everywhere. The **library** differs by framework, so it dispatches to a reference file for the actual API.

---

## Which library does this project use?

The brief or plan names the framework (else run **`frontend-standard`** detection). Read the matching reference:

| Framework | Library | Read |
|---|---|---|
| TanStack Start, React SPA (Vite) | `react-i18next` | **`references/react-i18next.md`** (on Start also its section 8, server rendering) |
| Next.js (App Router) | `next-intl` | **`references/next-intl.md`** |

Quick confirmation from `package.json`: `react-i18next` ⇒ the Vite path; `next-intl` ⇒ the Next.js path. They are not interchangeable and a project uses one, not both.

> Don't guess the API from memory — the two libraries look similar and differ in exactly the places that break silently: interpolation syntax, plural syntax, and how you get a translator inside async server code.

---

## Core Invariants (always enforced)

- **No literal user-visible strings in components, schemas, or constants.** If a human reads it, it goes through `t()`. Framework defaults count: the router's not-found and error components render their own English text, so the app gives them translated components.
- **Every key exists in `en` and `lo`.** A key added to one file only will render as the raw key path in the other language — which looks like a bug to users and is invisible in code review. Add both in the same change.
- **Option lists store keys, not labels.** Translate at render time, so the same constant works in every language.
- **Never build a sentence by concatenating translated fragments.** Word order differs between languages; `t('you have') + count + t('messages')` is unfixable in Lao. Use the interpolation and rich-text tools in the reference file instead.
- **Key names describe meaning, not appearance.** `common.save`, not `common.blueButtonTopRight`.

---

## Key architecture (identical in both libraries)

The namespace layout carries over unchanged between frameworks — only the file layout and lookup syntax differ:

| Group | Purpose | Example key |
|---|---|---|
| `common.*` | Shared UI labels and actions | `common.save`, `common.cancel`, `common.saving` |
| `fields.*` | Field names, reused across features and error messages | `fields.email`, `fields.phoneNumber` |
| `validation.*` | Generic client-side validation messages | `validation.required`, `validation.maxLength` |
| `<feature>.*` | Everything specific to one feature | `ministries.createSuccess`, `ministries.title` |
| `<feature>.validation.*` | Validation messages only that feature uses | `ministries.validation.codeFormat` |
| `errors.*` | API/business errors by category | `errors.http.404`, `errors.field.required`, `errors.unknown` |
| `common.errors.<code>` | One error code of the Go API | `common.errors.4090101` (`coded`), `common.errors.CONFLICT` (`classic`) |
| `apiValidation.*` | Existing Vite apps only: server-side field validation, matched by message pattern | `apiValidation.required` |

Use **camelCase** for key segments (`createSuccess`, never `create_success`). Nest under the feature name so a feature's keys can be found, reviewed, and deleted as a unit.

### Shared `validation.*` keys

These exist for every project and cover most form rules. Reach for an existing one before inventing a key:

| Key | Parameters | Use for |
|---|---|---|
| `validation.required` | — | Field is empty / required |
| `validation.minLength` | `min` | Minimum character count |
| `validation.maxLength` | `max` | Maximum character count |
| `validation.email` | — | Email format |
| `validation.number` | — | Must be a number |
| `validation.positive` | — | Must be positive |
| `validation.min` | `min` | Numeric minimum |
| `validation.max` | `max` | Numeric maximum |
| `validation.passwordMismatch` | — | Password confirmation |

Need something not on this list? If it's generic, add it under `validation.*` in both locale files. If only one feature uses it, put it under `<feature>.validation.*` so it doesn't accumulate in the shared namespace.

> The **parameter names** are the same in both libraries (`t('validation.maxLength', { max: 255 })`), even though the message-file syntax differs (`{{max}}` in i18next, `{max}` in next-intl). That's why the Zod factory pattern below ports across frameworks unchanged.

---

## Validation messages: the schema factory pattern

A Zod schema that produces user-visible messages can't be a module-level constant, because it would capture whatever language was loaded at import time. Make it a **factory that takes the translator** and call it where the language is known:

```ts
export const getFeatureSchema = (t: Translator) =>
  z.object({
    name: z.string().min(1, t('validation.required')).max(255, t('validation.maxLength', { max: 255 })),
    email: z.email(t('validation.email')),
  })

export type FeatureFormData = z.infer<ReturnType<typeof getFeatureSchema>>
```

The call shape is identical in both frameworks; only where the translator comes from changes:

| | Getting the translator | Notes |
|---|---|---|
| TanStack Start, React SPA (Vite) | `const { t } = useTranslation()` in the component | One source: the client (on Start a server function that validates input has no translator; return field errors by code) |
| Next.js | `useTranslations()` in a component, `await getTranslations()` in server code | A form validates on the client; the Server Action re-validates on the server and needs its own translator |

On Next.js this matters more than it looks: the schema runs **twice** — once in the form for UX, once in the Server Action as the real security boundary. Both need messages, and the server one can't use a hook. See `references/next-intl.md` → "Server Actions and Zod", and `nextjs-server-actions` for how the action itself is wired.

---

## Sentences containing components

The most common reason people give up and hardcode a string is a sentence with something *inside* it:

> Read our **terms of service** before continuing.

Concatenating three pieces breaks in any language whose word order differs, and splitting it into three keys makes translators guess the context. Both libraries solve this by letting the **message own the whole sentence** with placeholder tags that map to components:

```json
{ "terms": "Read our <link>terms of service</link> before continuing." }
```

| | API | Read |
|---|---|---|
| react-i18next | `<Trans i18nKey="terms" components={{ link: <Link to="/terms" /> }} />` | `references/react-i18next.md` → Trans |
| next-intl | `t.rich('terms', { link: (chunks) => <Link href="/terms">{chunks}</Link> })` | `references/next-intl.md` → Rich text |

Same idea, different spelling. The rule to carry: **one key per sentence, tags for the parts that need components.**

---

## Errors

Errors reach the user from two places and are translated differently:

- **API errors on Start and Next.js** — the server side turns the Go body into an `AppError` and the component shows `errorText(error)`: the translation of its code (`common.errors.<code>`), then `errors.http.<status>`, then the server's own sentence. One helper serves both response standards (`classic` and `coded`). Read `references/api-errors.md` before you show an error or add a code, and `references/api-external.md` too when `AGENTS.md` says `Response: external` (a backend somebody else designed).
- **Fields of a 422** — `fieldText(field)` under the input, by the rule that failed (`errors.field.<tag>`).
- **Existing Vite apps** — `useAPIErrorTranslator()` (see `react-standard` → `references/api-error-translator.md`).

When the backend adds a code, register it in every locale file at the same time.

---

## Adding a key — checklist

1. Pick the smallest namespace that fits (`common.*` / `fields.*` / `<feature>.*`), camelCase.
2. Add it to the **English** message file.
3. Add it to the **Lao** message file — same change, not "later".
4. Use it through the framework's translator; never inline the string as a fallback "just for now".
5. If it's a validation message, wire it through the schema factory rather than the component.
6. If it's an API error code: `references/api-errors.md` (on an existing Vite app, the error translator).

---

## Lao text that is not written yet

A `lo` cell of `01-design.md` that says `TBD [native review]` is a note to people, never a value. Put the key in both locale files with the **English text** as the `lo` value, so a user never sees `TBD`, a raw key or an empty label, and list the key under `Awaiting Lao text` in `04-fe-done.md`. Do not write the Lao sentence yourself. The same holds for a new key with no design spec whose Lao text you are unsure of: write it yourself only for a label of one to three common words. When the reviewed text arrives, replace the value and take the key off the list.

## Reference files

| File | Read it when |
|---|---|
| `references/react-i18next.md` | The project is TanStack Start or a React SPA on Vite: `useTranslation`, the `<Trans>` component in depth, interpolation and plural syntax, config, language switching |
| `references/next-intl.md` | The project is Next.js: App Router setup, Server vs Client Components, `getTranslations` in Server Actions and metadata, ICU syntax, `t.rich`, TypeScript-typed keys, locale switching |

Related skills: **`frontend-standard`** (which framework), **`tanstack-form`** (where the schema factory is consumed), **`nextjs-server-actions`** (server-side validation messages), **`react-standard`** / **`nextjs-standard`** (where i18n is bootstrapped).
