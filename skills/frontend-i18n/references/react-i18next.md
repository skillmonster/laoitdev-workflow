# react-i18next (TanStack Start and React SPA on Vite)

Sections 1 to 7 are written for the Vite SPA setup. On **TanStack Start** the component-side API (`useTranslation`, `<Trans>`, interpolation, plurals, type-safe keys) is identical; the bootstrapping and language switching differ: read **section 8** instead of the config described below.

The Vite project uses `i18next` + `react-i18next` with a **single `translation` namespace**, so every key is addressed by its full path (`ministries.createSuccess`) with no namespace argument. Config and bootstrapping live in `src/core/config/i18n.config.ts`, imported for side effects in `__root.tsx` — see `react-standard` → `references/core-infrastructure.md`.

Message files: `src/assets/locales/en/translation.json` and `src/assets/locales/lo/translation.json`.

## Contents

1. [`useTranslation` in components](#1-usetranslation-in-components)
2. [Interpolation](#2-interpolation)
3. [Plurals](#3-plurals)
4. [The `<Trans>` component](#4-the-trans-component)
5. [Trans gotchas](#5-trans-gotchas)
6. [Switching language](#6-switching-language)
7. [Type-safe keys](#7-type-safe-keys)

---

## 1. `useTranslation` in components

Call the hook at the top of the component and pass every user-visible string through `t()`:

```tsx
const { t } = useTranslation()

<Button>{t('common.save')}</Button>
<Typography variant="h5">{t('ministries.edit')}</Typography>
<TextField label={t('fields.email')} placeholder={t('ministries.emailPlaceholder')} />
```

**Option lists store keys and translate at render time**, so one constant serves every language:

```ts
export const GROUP_OPTIONS = [
  { value: 'CENTER', label: 'ministries.groups.CENTER' },
  { value: 'PROVINCE', label: 'ministries.groups.PROVINCE' },
] as const
```

```tsx
{GROUP_OPTIONS.map((opt) => (
  <MenuItem key={opt.value} value={opt.value}>{t(opt.label)}</MenuItem>
))}
```

Never do this:

```tsx
<Button>Save</Button>              // hardcoded
label="ຊື່"                        // hardcoded, and now only Lao users can read it
const label = 'Province'           // a constant is still a hardcoded string
```

---

## 2. Interpolation

i18next uses **double** braces. (next-intl uses single — the most common copy-paste mistake when moving between the two projects.)

```json
{ "dashboard": { "welcome": "Welcome back, {{name}}!" } }
```

```tsx
t('dashboard.welcome', { name: user.name })
```

Values are HTML-escaped by default, which is what you want for anything user-supplied. If a value legitimately contains markup, don't reach for `escapeValue: false` globally — use `<Trans>` (§4) so the markup comes from your code, not from data.

---

## 3. Plurals

i18next selects a **suffixed key** based on `count` and the language's CLDR plural categories:

```json
{
  "inbox": {
    "messages_one": "You have {{count}} message",
    "messages_other": "You have {{count}} messages"
  }
}
```

```tsx
t('inbox.messages', { count: unread.length })
```

Two things specific to this project:

- **`count` is a magic option name.** Passing `{ total: 5 }` won't select a plural form; it must be `count`.
- **Lao has a single plural category (`other`).** So `lo/translation.json` needs only `messages_other`, while `en` needs `_one` and `_other`. A missing `_one` in English silently falls back to the singular-less form and reads wrong — check both files when adding a counted string.

---

## 4. The `<Trans>` component

`t()` returns a string, so it can't contain a `<Link>` or a `<strong>`. `<Trans>` exists for exactly that case — and only that case. If the sentence has no elements inside it, `t()` is simpler, faster, and easier to review; reach for `<Trans>` when you'd otherwise be tempted to split one sentence across several keys.

### Named components (use this form)

```tsx
import { Trans } from 'react-i18next'

<Trans
  i18nKey="ministries.termsNotice"
  components={{
    bold: <strong />,
    terms: <Link to="/terms" />,
  }}
/>
```

```json
{ "ministries": { "termsNotice": "Please read our <terms>terms of service</terms> before <bold>submitting</bold>." } }
```

The tag names in the message are the keys of `components`. Translators see a complete sentence with obvious placeholders, and the Lao translation is free to reorder the pieces — which is the entire point.

### With interpolated values

```tsx
<Trans
  i18nKey="ministries.assignedTo"
  values={{ name: user.name }}
  components={{ bold: <strong /> }}
/>
```

```json
{ "assignedTo": "Assigned to <bold>{{name}}</bold>" }
```

Prefer the explicit `values` prop over inline `{{ name }}` inside JSX children — the inline form triggers a TypeScript error (`Type '{ name: string; }' is not assignable to type 'ReactNode'`) and needs an ugly cast to silence.

### With a count

```tsx
<Trans
  i18nKey="ministries.selectedCount"
  count={selected.length}
  values={{ count: selected.length }}
  components={{ bold: <strong /> }}
/>
```

```json
{
  "selectedCount_one": "<bold>{{count}}</bold> ministry selected",
  "selectedCount_other": "<bold>{{count}}</bold> ministries selected"
}
```

### Indexed form (legacy — recognize it, don't write it)

Older code numbers the tags by child position:

```json
{ "old": "Hello <1>{{name}}</1>, you have {{count}} unread." }
```

It works, but any edit to the JSX children silently renumbers every tag and breaks all translations at once. When touching such a key, migrate it to named components.

### Simple HTML passthrough

Basic formatting tags can appear in a message without being declared, when `transSupportBasicHtmlNodes` is on (the default) and the tag is in `transKeepBasicHtmlNodesFor` (`br`, `strong`, `i`, `p` by convention):

```json
{ "multiline": "First line<br/>second line" }
```

Keep this for genuinely presentational markup. Anything with behaviour — a link, a button, anything with `className` or props — must go through `components`.

---

## 5. Trans gotchas

Things that cost an afternoon if you don't know them:

- **`<Trans>` only interpolates. It does not subscribe to language changes.** Call `useTranslation()` somewhere in the same component (you usually already do) so the component re-renders when the language switches; otherwise the sentence keeps the language it first rendered in.
- **Reserved tag names.** `link`, `img`, and other HTML element names can't be used as `components` keys — they collide with the basic-HTML handling. Name them `terms`, `docsLink`, `profile`, etc.
- **JSX whitespace is significant.** Line breaks and indentation inside `<Trans>` children become part of the default value, so a reformat can invalidate the key match. Passing `i18nKey` explicitly (as above) makes the component immune to this — another reason to always pass it.
- **One sentence per key.** If you find yourself nesting `<Trans>` inside `<Trans>`, the message is doing too much; split it at a sentence boundary, not mid-clause.

---

## 6. Switching language

```tsx
const { i18n } = useTranslation()

await i18n.changeLanguage('lo')
```

Persist the choice (`storageCache` + `STORAGE_KEYS`, see `react-standard`) and read it back in `i18n.config.ts` so a refresh keeps the user's language. Anything rendered through `t()` or a `<Trans>` whose component subscribes via `useTranslation()` updates automatically.

Date and number formatting is separate from i18next here — the date-picker localization lives in the theme skill (`LocalizationProvider` + adapter locale). Keep the two in sync when switching languages.

---

## 7. Type-safe keys

Augment i18next's `CustomTypeOptions` so `t()` autocompletes and a typo becomes a compile error rather than a key rendered on screen:

```ts
// src/types/i18next.d.ts
import 'i18next'
import type en from '@/assets/locales/en/translation.json'

declare module 'i18next' {
  interface CustomTypeOptions {
    defaultNS: 'translation'
    resources: { translation: typeof en }
  }
}
```

With this in place, the English file is the schema: a key that exists only in `lo` is a type error at every call site, which is the earliest possible place to catch the mismatch.

---

## 8. TanStack Start: server rendering

The Vite setup above imports a **global** i18next config for its side effects. Do not do that on Start: the server handles many users at once, and a shared instance can show one user another user's language. Use **one i18next instance per render tree** (per request on the server, once in the browser). Checked on `@tanstack/react-start` 1.170.1: 40 concurrent requests on a production build with alternating `lo` and `en` cookies, no response contained the other language, Lao text was not escaped, and the browser console stayed empty.

```ts
// server/lang.functions.ts: the language comes from a cookie
export const getLang = createServerFn({ method: 'GET' }).handler(
  async (): Promise<'lo' | 'en'> => (getCookie('lang') === 'lo' ? 'lo' : 'en'),
)
```

```tsx
// i18n/provider.tsx
export function I18nProvider({ lang, children }: { lang: Lang; children: React.ReactNode }) {
  const [i18n] = React.useState(() => {
    const instance = createInstance()
    void instance.use(initReactI18next).init({
      lng: lang, fallbackLng: 'en', resources, interpolation: { escapeValue: false }, initAsync: false,
    })
    return instance
  })
  return <I18nextProvider i18n={i18n}>{children}</I18nextProvider>
}
```

```tsx
// routes/__root.tsx
beforeLoad: async () => ({ lang: await getLang() }),
component: function Root() {
  const { lang } = Route.useRouteContext()
  return <I18nProvider lang={lang}><Outlet /></I18nProvider>
},
```

Rules:

- Import the message files into the bundle (`resources`) and initialize synchronously (`initAsync: false`). Loading them asynchronously on the server renders raw keys.
- The locale comes from the cookie on the server and in the browser, never from `navigator.language` while rendering, so the first browser render matches the server HTML.
- `beforeLoad` runs on each client navigation, so `getLang` is one request per navigation. If that matters, move it to a root `loader` with a long `staleTime` (not tried).
- Type-safe keys (section 7) and `<Trans>` work as written.
- Switching language: write the `lang` cookie from a server function, then `router.invalidate()` so the root context reloads (not run). Format dates and numbers with the same locale and a time zone cookie, never the browser default, or the server and browser text differ.
- Keep the `lang` cookie `SameSite=Lax`; it is not a secret.

