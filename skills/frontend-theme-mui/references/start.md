# MUI on TanStack Start

Checked with `@mui/material` 7.3.11, `@emotion/react` 11.14, on `@tanstack/react-start` 1.170.1: a production build served MUI pages with the Emotion `<style>` tags in the server HTML, the page text in the HTML, no server errors and no browser warnings; with `mui-mode=dark` stored, a reload gave a dark page with no hydration warning. **Not run:** MUI 9, `material-react-table`, the project's custom palette below (the test used the default one), a dev server without `ssr.noExternal`.

## Why the Vite provider cannot be reused as it is

`references/contexts.md` stores the mode in `localStorage` and the Vite app mounts its providers in `main.tsx`. On Start the page is rendered on the server first: `localStorage` does not exist there, so a provider that reads it while rendering makes the server render fail (an empty shell with HTTP 200, `start-standard` → `references/rendering.md`), and a mode known only in the browser makes the first browser render differ from the server HTML.

## Providers in `__root.tsx`

```tsx
const theme = createTheme({
  cssVariables: { colorSchemeSelector: 'class' },
  colorSchemes: { light: true, dark: true },   // put the project palette tokens inside each scheme
})

function Providers({ children }: { children: React.ReactNode }) {
  const [cache] = React.useState(() => createCache({ key: 'css' }))   // one cache per request on the server
  return (
    <CacheProvider value={cache}>
      <ThemeProvider theme={theme}>
        <CssBaseline />
        {children}
      </ThemeProvider>
    </CacheProvider>
  )
}

function RootDocument({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <head><HeadContent /></head>
      <body>
        <InitColorSchemeScript attribute="class" />   {/* sets light/dark on <html> before first paint */}
        <Providers>{children}</Providers>
        <Scripts />
      </body>
    </html>
  )
}
```

Imports: `createCache` from `@emotion/cache`, `CacheProvider` from `@emotion/react`, `ThemeProvider`, `CssBaseline`, `createTheme` from `@mui/material`, `InitColorSchemeScript` from `@mui/material/InitColorSchemeScript`. Add `@emotion/cache` to the dependencies with `bun add @emotion/cache`.

- Put the project palette, typography and component defaults of this skill into `createTheme` (each color scheme takes its own palette). The mode is no longer a custom context: use `useColorScheme()` from `@mui/material/styles`.
- `useColorScheme().mode` is `undefined` until the browser has hydrated. Render `null` (or a placeholder) for a mode toggle until it is set.
- The data-dependent providers (i18n, the Query client, a snackbar, auth data) go in the root route's `component`, not in `shellComponent`, so they can read route data. Order inside: i18n, Query, then the snackbar and confirm dialog contexts of `contexts.md`.
- `LocalizationProvider` for the date pickers stays inside the theme provider as on Vite; give it the same locale as i18next (from the cookie).
- Navigation: `Link as RouterLink` from `@tanstack/react-router` works the same as in `references/components.md`.

## Build notes

- The official TanStack MUI example sets `ssr: { noExternal: ['@mui/*'] }` in `vite.config.ts`. A production build of MUI 7 worked without it; keep it if a dev-server error about MUI modules appears.
- Fonts: import the font CSS with `?url` and add it to the root route's `head().links`.
