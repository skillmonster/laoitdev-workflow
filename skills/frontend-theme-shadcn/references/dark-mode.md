# Dark / Light Mode

shadcn dark mode is **class-based**: a `.dark` class on `<html>` flips every CSS-variable token at once (see `references/tokens.md`). No per-component theming needed.

On Tailwind v4 the `dark:` utilities only follow the `.dark` class when the CSS file declares `@custom-variant dark (&:is(.dark *));` (shadcn init writes it). Keep that line.

## Next.js — `next-themes`

```
bun add next-themes
```

Theme provider (client component):

```tsx
// src/core/theme-provider.tsx
'use client'
import { ThemeProvider as NextThemesProvider } from 'next-themes'

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  return (
    <NextThemesProvider attribute="class" defaultTheme="system" enableSystem disableTransitionOnChange>
      {children}
    </NextThemesProvider>
  )
}
```

Mount in the root layout and add `suppressHydrationWarning` to `<html>` (next-themes writes the class before hydration):

```tsx
// src/app/layout.tsx
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body>
        <Providers>{children}</Providers>   {/* Providers wraps ThemeProvider + QueryClientProvider */}
      </body>
    </html>
  )
}
```

## Vite (client-only SPA) — minimal provider

No `next-themes`; toggle the class yourself and persist to `localStorage`. **This provider is for a client-only SPA.** It reads `localStorage` while rendering, so on a server-rendered stack (TanStack Start) the server render fails; use the Start section below.

```tsx
'use no memo'
import { createContext, useContext, useEffect, useState } from 'react'

type Mode = 'light' | 'dark'
const ThemeContext = createContext<{ mode: Mode; toggle: () => void }>({ mode: 'light', toggle: () => {} })

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [mode, setMode] = useState<Mode>(() => (localStorage.getItem('theme') as Mode) ?? 'light')
  useEffect(() => {
    document.documentElement.classList.toggle('dark', mode === 'dark')
    localStorage.setItem('theme', mode)
  }, [mode])
  return (
    <ThemeContext.Provider value={{ mode, toggle: () => setMode((m) => (m === 'dark' ? 'light' : 'dark')) }}>
      {children}
    </ThemeContext.Provider>
  )
}
export const useThemeMode = () => useContext(ThemeContext)
```

## TanStack Start — script in `<head>`, provider that matches on first render

Checked on a production build of `@tanstack/react-start` 1.170.1 with plain CSS dark rules (not with shadcn components or Tailwind). The Vite provider above, mounted on Start, made the server render throw: the response was HTTP 200 with an empty shell and the page appeared only after the browser ran JavaScript. This pattern worked: with `theme=dark` stored, a reload gave `class="dark"`, the dark background, the right label and an empty console.

```tsx
// theme/provider.tsx
export const themeInitScript = `(function(){try{if(localStorage.getItem('theme')==='dark')document.documentElement.classList.add('dark')}catch(e){}})()`

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [mode, setMode] = React.useState<'light' | 'dark' | null>(null)   // same on the server and the first client render
  React.useEffect(() => {
    setMode(document.documentElement.classList.contains('dark') ? 'dark' : 'light')
  }, [])
  React.useEffect(() => {
    if (mode === null) return
    document.documentElement.classList.toggle('dark', mode === 'dark')
    localStorage.setItem('theme', mode)
  }, [mode])
  // provide { mode, toggle } through context as in the Vite section
}
```

```tsx
// routes/__root.tsx, inside RootDocument
<html lang="en" suppressHydrationWarning>
  <head>
    <HeadContent />
    <script dangerouslySetInnerHTML={{ __html: themeInitScript }} />
  </head>
```

- The script is blocking, so the class is set before the first paint: no flash.
- `suppressHydrationWarning` on `<html>` is the only place it is allowed here, because the script changes the class before React hydrates.
- Draw the toggle's icon or label with the `dark:` variant or CSS (`html.dark .when-dark`), not from `mode`, so the markup is identical on the server and in the browser (the Sun/Moon button below already does this).
- `next-themes` is not used on Start and was not tried there.

## Toggle button

```tsx
'use client'
import { useTheme } from 'next-themes'         // Vite: use useThemeMode() above
import { Moon, Sun } from 'lucide-react'
import { Button } from '@/components/ui/button'

export function ThemeToggle() {
  const { theme, setTheme } = useTheme()
  return (
    <Button variant="ghost" size="icon" aria-label="Toggle theme"
      onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}>
      <Sun className="h-5 w-5 rotate-0 scale-100 transition-all dark:-rotate-90 dark:scale-0" />
      <Moon className="absolute h-5 w-5 rotate-90 scale-0 transition-all dark:rotate-0 dark:scale-100" />
    </Button>
  )
}
```

## Rules

- Every custom component must read from tokens (`bg-background`, `text-foreground`) so it flips automatically. If you ever write `bg-white`/`text-black`, dark mode breaks — use `bg-background`/`text-foreground`.
- Test both modes. A component that only looks right in light mode almost always has a hardcoded color.
- Persist the choice (`next-themes` does this automatically; the Vite provider writes `localStorage`).
