# Rendering rules (SSR, hydration, theme, i18n)

The first browser render must produce the same markup as the server. A mismatch is a hydration error. The cause is almost always a value the server cannot know: locale, time zone, the stored theme, the clock, a random id, `window`.

## Rules

1. Never read `localStorage`, `window`, `document`, `Date.now()` or `Math.random()` while rendering. Read them in an effect, or behind `<ClientOnly>`.
2. Get locale and time zone from a cookie (a server function reads it) so both sides use the same value.
3. If the server throws while rendering, the response is **HTTP 200** with an empty shell (`<!--$!--><template></template>`) and the page renders in the browser *(checked)*. Look at the server log after every new route.
4. `suppressHydrationWarning` hides a warning and does not make the values match. Use it only on `<html>` (the theme script) or on a single node that is known to differ.
5. Per-route SSR control (`ssr` option, *docs*): `true` (default) runs `beforeLoad`, `loader` and render on the server; `'data-only'` runs `beforeLoad` and `loader` on the server and renders in the browser; `false` runs everything in the browser. A child can only be stricter than its parent. If the root is `ssr: false`, keep `shellComponent` (it always renders on the server).

## Dark mode: script in `<head>`, provider that matches on first render

*(checked)* A provider that reads `localStorage` in `useState(() => ...)` fails on the server (rule 3). This pattern works with CSS-only dark styles (Tailwind `dark:` or `.dark` rules):

```tsx
// theme/provider.tsx
export const themeInitScript = `(function(){try{if(localStorage.getItem('theme')==='dark')document.documentElement.classList.add('dark')}catch(e){}})()`

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [mode, setMode] = React.useState<'light' | 'dark' | null>(null) // same value on server and first client render
  React.useEffect(() => { setMode(document.documentElement.classList.contains('dark') ? 'dark' : 'light') }, [])
  React.useEffect(() => {
    if (mode === null) return
    document.documentElement.classList.toggle('dark', mode === 'dark')
    localStorage.setItem('theme', mode)
  }, [mode])
  // expose { mode, toggle }
}
```

```tsx
// __root.tsx RootDocument
<html lang="en" suppressHydrationWarning>
  <head>
    <HeadContent />
    <script dangerouslySetInnerHTML={{ __html: themeInitScript }} />
  </head>
```

Render the toggle's label with CSS (`.when-light` / `.when-dark` shown by `html.dark`), not from `mode`, so the markup is identical on both sides. With `theme=dark` stored, a reload gave `class="dark"`, a dark background and an empty console.

**MUI 7** has this built in *(checked)*: `createTheme({ cssVariables: { colorSchemeSelector: 'class' }, colorSchemes: { light: true, dark: true } })`, `<InitColorSchemeScript attribute="class" />` at the top of `<body>`, and `useColorScheme()` (its `mode` is `undefined` until hydration, so render `null` until it is set). Emotion cache: `const [cache] = React.useState(() => createCache({ key: 'css' }))` inside the providers component (one per request on the server), then `CacheProvider` > `ThemeProvider` > `CssBaseline`. Emotion's `<style>` tags arrive in the server HTML.

## i18n: one instance per request

*(checked: 40 concurrent requests on the production build, no mix)*

```ts
// server/lang.functions.ts
export const getLang = createServerFn({ method: 'GET' }).handler(
  async (): Promise<'lo' | 'en'> => (getCookie('lang') === 'lo' ? 'lo' : 'en'),
)
```

```tsx
// root route
beforeLoad: async () => ({ lang: await getLang() }),
component: function Root() {
  const { lang } = Route.useRouteContext()
  return <I18nProvider lang={lang}><Outlet /></I18nProvider>
},
```

```tsx
// I18nProvider: createInstance inside useState, synchronous init, resources bundled
const [i18n] = React.useState(() => {
  const instance = createInstance()
  void instance.use(initReactI18next).init({ lng: lang, fallbackLng: 'en', resources, interpolation: { escapeValue: false }, initAsync: false })
  return instance
})
```

Never use the global `i18next` instance on the server. `beforeLoad` re-runs on each client navigation, so `getLang` costs one request per navigation; if that matters, move it to a root loader with a long `staleTime` (not tried). Lao text is sent unescaped.

## Prerender, SPA mode (docs, not run)

- Static prerendering: `tanstackStart({ prerender: { enabled: true, crawlLinks: true } })`. Routes with path params and layout routes are not found automatically; they must be linked.
- SPA mode: `tanstackStart({ spa: { enabled: true } })` prerenders only the root into `/_shell.html`; the CDN must rewrite unknown paths to it and let `/_serverFn/*` through.
- ISR has no framework feature: use `Cache-Control` (`s-maxage`, `stale-while-revalidate`) and a CDN. See `deploy.md`.
