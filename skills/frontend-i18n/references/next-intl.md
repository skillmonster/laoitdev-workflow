# next-intl (Next.js App Router)

`next-intl` replaces `react-i18next` on Next.js. It isn't a port — it's built around the server/client split, so the translator you reach for depends on *where the code runs*, and the message syntax is ICU rather than i18next's.

This project uses the **without-i18n-routing** setup: URLs stay `/users`, `/ministries` (no `/en/` prefix) and the locale comes from a cookie, matching the language toggle the Vite app already has. That means **no `[locale]` segment, no proxy/middleware, no navigation wrapper** — a lot less machinery than next-intl's routed setup. See §10 if the app ever needs per-language URLs.

## Contents

1. [Wiring it up](#1-wiring-it-up)
2. [Message files](#2-message-files)
3. [ICU syntax — and how it differs from i18next](#3-icu-syntax--and-how-it-differs-from-i18next)
4. [Which translator, where](#4-which-translator-where)
5. [Rich text: the `<Trans>` equivalent](#5-rich-text-the-trans-equivalent)
6. [Client Components and bundle size](#6-client-components-and-bundle-size)
7. [Server Actions and Zod](#7-server-actions-and-zod)
8. [Switching the locale](#8-switching-the-locale)
9. [Type-safe keys](#9-type-safe-keys)
10. [If you later need locale in the URL](#10-if-you-later-need-locale-in-the-url)

---

## 1. Wiring it up

```bash
bun add next-intl
```

Four files, once per project:

```ts
// next.config.ts
import type { NextConfig } from 'next'
import createNextIntlPlugin from 'next-intl/plugin'

const nextConfig: NextConfig = {}

export default createNextIntlPlugin()(nextConfig)
```

```ts
// src/i18n/request.ts — runs per request on the server
import { cookies } from 'next/headers'
import { getRequestConfig } from 'next-intl/server'

const LOCALES = ['en', 'lo'] as const
const DEFAULT_LOCALE = 'en'

export default getRequestConfig(async () => {
  const cookieLocale = (await cookies()).get('NEXT_LOCALE')?.value
  const locale = LOCALES.includes(cookieLocale as never) ? cookieLocale! : DEFAULT_LOCALE

  return {
    locale,
    messages: (await import(`../../messages/${locale}.json`)).default,
  }
})
```

```tsx
// src/app/layout.tsx
import { NextIntlClientProvider } from 'next-intl'
import { getLocale } from 'next-intl/server'

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale()

  return (
    <html lang={locale}>
      <body>
        <NextIntlClientProvider>{children}</NextIntlClientProvider>
      </body>
    </html>
  )
}
```

`NextIntlClientProvider` picks up the locale and messages from the request config automatically — you don't pass them explicitly unless you're narrowing what reaches the client (§6). Setting `lang={locale}` on `<html>` matters for screen readers, hyphenation, and font fallback, so don't skip it.

The cookie name is your choice here (nothing reads it but `request.ts`); `NEXT_LOCALE` is the convention next-intl uses in its routed setup, so staying with it keeps a future migration boring.

---

## 2. Message files

```
messages/
├── en.json
└── lo.json
```

The namespace layout from the hub skill carries over unchanged — the top-level keys become next-intl namespaces:

```json
{
  "common": { "save": "Save", "cancel": "Cancel", "saving": "Saving…" },
  "fields": { "email": "Email", "phoneNumber": "Phone number" },
  "validation": {
    "required": "This field is required",
    "maxLength": "Must be at most {max} characters"
  },
  "ministries": {
    "title": "Ministries",
    "createSuccess": "Ministry created successfully",
    "validation": { "codeFormat": "Code must be alphanumeric" }
  },
  "errors": { "http": { "404": "Not found" } }
}
```

Scope to a namespace in the component that uses it — shorter calls and better autocomplete:

```tsx
const t = useTranslations('ministries')
t('createSuccess')

const tCommon = useTranslations('common')
tCommon('save')
```

`useTranslations()` with no argument gives you full paths (`t('ministries.createSuccess')`), which is handy in shared components that draw from several namespaces.

---

## 3. ICU syntax — and how it differs from i18next

This table is the migration cheat sheet. Every row is a silent failure if you get it wrong — the message renders with literal braces or the wrong plural form rather than throwing.

| | react-i18next | next-intl (ICU) |
|---|---|---|
| Interpolation | `"Hello {{name}}"` | `"Hello {name}"` |
| Call | `t('k', { name })` | `t('k', { name })` — same |
| Plurals | suffixed keys `k_one` / `k_other` | one key, inline: `{count, plural, one {# item} other {# items}}` |
| Number in plural | `{{count}}` | `#` |
| Select / gender | not built in | `{gender, select, female {She} male {He} other {They}}` |
| Ordinals | not built in | `{n, selectordinal, one {#st} other {#th}}` |
| Rich text | `<Trans components={{…}}>` | `t.rich('k', { tag: (chunks) => … })` |
| Escaping a brace | n/a | wrap in single quotes: `'{name}'` |

Plurals in one key instead of two suffixed keys:

```json
{ "inbox": { "messages": "You have {count, plural, =0 {no messages} one {# message} other {# messages}} " } }
```

```tsx
t('messages', { count: unread.length })
```

**Lao has a single plural category (`other`)**, so `lo.json` needs only the `other` branch while `en.json` needs `one` and `other`. ICU keeps both in one key, which makes that asymmetry visible in a diff — a real advantage over i18next's suffixes here.

---

## 4. Which translator, where

The rule: **hooks in components, `await` in async code.**

| Where you are | Use | Import from |
|---|---|---|
| Server Component (not `async`) | `useTranslations('ns')` | `next-intl` |
| Client Component (`'use client'`) | `useTranslations('ns')` | `next-intl` |
| `async` Server Component | `await getTranslations('ns')` | `next-intl/server` |
| Server Action | `await getTranslations('ns')` | `next-intl/server` |
| `generateMetadata` | `await getTranslations('ns')` | `next-intl/server` |
| Route Handler | `await getTranslations({ locale, namespace })` | `next-intl/server` |

`useTranslations` being usable in *both* Server and Client Components is the part that surprises people coming from react-i18next: a plain, non-async, non-interactive component renders on the server and still calls the hook. Nothing needs `'use client'` just to translate.

```tsx
// Server Component — no 'use client', no await
import { useTranslations } from 'next-intl'

export function MinistryHeader() {
  const t = useTranslations('ministries')
  return <h1>{t('title')}</h1>
}
```

```tsx
// async Server Component — hooks aren't available, so await instead
import { getTranslations } from 'next-intl/server'

export default async function Page() {
  const t = await getTranslations('ministries')
  const data = await ministryService.getAll(params, token)
  return <h1>{t('title')} ({data.total})</h1>
}
```

```ts
// generateMetadata
export async function generateMetadata() {
  const t = await getTranslations('ministries')
  return { title: t('title') }
}
```

Route Handlers have no request-scoped locale from the layout, so pass it explicitly — from a query param, a header, or by reading the cookie yourself.

---

## 5. Rich text: the `<Trans>` equivalent

Same problem as i18next's `<Trans>` — a sentence containing a component — solved with a function per tag instead of a component map:

```json
{ "ministries": { "termsNotice": "Please read our <terms>terms of service</terms> before <bold>submitting</bold>." } }
```

```tsx
const t = useTranslations('ministries')

t.rich('termsNotice', {
  terms: (chunks) => <Link href="/terms">{chunks}</Link>,
  bold: (chunks) => <strong>{chunks}</strong>,
})
```

`chunks` is the text between the tags — translators can move the tagged span anywhere in the sentence and it still renders correctly, which is the whole reason not to concatenate.

Two siblings, both narrower:

- **`t.markup('k', { bold: (chunks) => \`<b>${chunks}</b>\` })`** returns a *string* rather than JSX. Use it when the result must be a plain string (a `title` attribute, a document title).
- **`t.raw('k')`** returns the message untouched, with no ICU parsing. Only for content you control and intend to feed to `dangerouslySetInnerHTML` — treat any use of it as needing review.

If the same tag mapping repeats across the app (a brand link, `<strong>`), set it once as a default in `NextIntlClientProvider` / request config rather than re-declaring it at every call site.

---

## 6. Client Components and bundle size

By default every message reaches the client bundle, because `NextIntlClientProvider` in the root layout hands the whole message object down. For a small admin app that's fine and the setup stays simple. When the bundle starts to matter, in increasing order of effort:

1. **Translate on the server and pass strings down as props or `children`.** A `'use client'` leaf that receives `label` doesn't need any messages at all. This is the best fix and usually the easiest.
2. **Push the state that forced `'use client'` into the URL** (filters, pagination, sorting — see `frontend-filter-pattern`), so the component can go back to being a Server Component.
3. **Scope the provider.** Wrap only the interactive subtree in its own `NextIntlClientProvider` and pass just the namespaces it needs; set `messages={null}` on the root one so nothing else ships.

One constraint that catches people: **functions can't be passed to a Client Component**, so `onError` and `getMessageFallback` on the provider require wrapping it in your own `'use client'` component.

---

## 7. Server Actions and Zod

This is where next-intl earns its place over a hand-rolled solution: a Server Action can get a real translator, so the schema factory pattern from the hub skill works on both sides of the boundary with the same code.

```ts
// features/ministries/schemas/ministry.schema.ts
import { z } from 'zod'

export type Translator = (key: string, values?: Record<string, unknown>) => string

export const getCreateMinistrySchema = (t: Translator) =>
  z.object({
    name: z.string().min(1, t('validation.required')).max(255, t('validation.maxLength', { max: 255 })),
    email: z.email(t('validation.email')),
  })
```

```ts
// features/ministries/actions/create-ministry.action.ts
'use server'
import { getTranslations } from 'next-intl/server'
import { authAction } from '@/core/safe-action'
import { getCreateMinistrySchema } from '../schemas/ministry.schema'

export const createMinistry = authAction
  .metadata({ actionName: 'createMinistry' })
  // async schema factory — runs per call, so it always uses the request's locale
  .inputSchema(async () => getCreateMinistrySchema(await getTranslations()))
  .action(async ({ parsedInput, ctx }) => {
    /* … */
  })
```

```tsx
// the form uses the same factory with the component's translator
const t = useTranslations()
const schema = getCreateMinistrySchema(t)
```

Notes that matter:

- Call `getTranslations()` **without a namespace** here, since the schema references `validation.*` across namespaces. Scope it if a schema only draws from one.
- Because `.inputSchema()` accepts an async factory that runs on every call, the locale is always the current request's — not whatever was loaded at import time.
- `returnValidationErrors(schema, …)` needs the same schema for type inference. With an async factory, **pass the factory function itself**, not its result.
- Messages generated in an action are rendered later on the client. If the user switches language in between, the toast keeps the old language — acceptable for transient messages, worth avoiding for anything persisted.

See **`nextjs-server-actions`** for the action client, error channels, and how validation errors reach the form.

---

## 8. Switching the locale

A Server Action writes the cookie and revalidates the tree:

```ts
// src/features/settings/actions/set-locale.action.ts
'use server'
import { cookies } from 'next/headers'
import { revalidatePath } from 'next/cache'

const LOCALES = ['en', 'lo'] as const

export async function setLocale(locale: (typeof LOCALES)[number]) {
  ;(await cookies()).set('NEXT_LOCALE', locale, {
    path: '/',
    maxAge: 60 * 60 * 24 * 365,
    sameSite: 'lax',
  })
  revalidatePath('/', 'layout')
}
```

`revalidatePath('/', 'layout')` is what makes the whole tree re-render in the new language — without it the cookie changes but the page keeps its server-rendered strings until the next navigation.

---

## 9. Type-safe keys

Augment next-intl's `AppConfig` so keys autocomplete and a typo fails the build instead of rendering a key path:

```ts
// src/global.ts  (must be included by tsconfig.json)
import type messages from '../messages/en.json'

declare module 'next-intl' {
  interface AppConfig {
    Locale: 'en' | 'lo'
    Messages: typeof messages
  }
}
```

English becomes the schema: a key that exists only in `lo.json` is an error at every call site, and `useTranslations('ministries')` narrows `t` to that namespace's keys. Typing the `Locale` also constrains every next-intl API that accepts or returns a locale, which catches a stray `'th'` at compile time.

---

## 10. If you later need locale in the URL

Prefix-based URLs (`/en/ministries`) are worth the extra machinery when pages must be shareable or crawlable per language — a public site, not an authenticated admin tool. Switching means adding: a `[locale]` route segment, `defineRouting` in `src/i18n/routing.ts`, `createNavigation` wrappers (locale-aware `Link`, `useRouter`, `redirect`) that replace the `next/link` and `next/navigation` imports everywhere, a `proxy.ts` (the Next.js 16 name for `middleware.ts`) running `createMiddleware(routing)`, and `generateStaticParams` for static rendering.

The message files, key architecture, `t.rich`, and the Server-Action pattern above are all unchanged — the migration is routing plumbing, not translation work. Read next-intl's "App Router → with i18n routing" guide when that day comes rather than half-adopting it now.
