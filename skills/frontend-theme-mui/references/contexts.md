# Contexts

There is no `AuthContext` in this project. Auth state lives in `RouterContext.auth`, populated in `__root.tsx` `beforeLoad`.

Two contexts exist:

- `ThemeProvider` — `src/core/config/ThemeProvider.tsx`
- `SnackbarProvider` — `src/shared/contexts/SnackbarContext.tsx`

---

## `core/config/ThemeProvider.tsx`

Wraps MUI `ThemeProvider` and `CssBaseline`. Persists mode to localStorage via `storageCache`.

```tsx
import { createContext, useState, useEffect, useMemo } from 'react'
import type { ReactNode } from 'react'
import { ThemeProvider as MuiThemeProvider } from '@mui/material/styles'
import { CssBaseline } from '@mui/material'
import { createAppTheme } from './theme.config'
import { storageCache } from '@/shared/utils'

type ThemeMode = 'light' | 'dark'

interface ThemeContextType {
  mode: ThemeMode
  toggleMode: () => void
  setMode: (mode: ThemeMode) => void
}

export const ThemeContext = createContext<ThemeContextType | undefined>(undefined)

const STORAGE_KEY = 'theme-mode'

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [mode, setModeState] = useState<ThemeMode>(() => {
    const stored = storageCache.get<ThemeMode>(STORAGE_KEY)
    if (stored === 'light' || stored === 'dark') return stored
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  })

  useEffect(() => { storageCache.set(STORAGE_KEY, mode) }, [mode])

  const setMode = (newMode: ThemeMode) => setModeState(newMode)
  const toggleMode = () => setModeState((prev) => (prev === 'dark' ? 'light' : 'dark'))
  const theme = useMemo(() => createAppTheme(mode), [mode])

  return (
    <ThemeContext.Provider value={{ mode, toggleMode, setMode }}>
      <MuiThemeProvider theme={theme}>
        <CssBaseline />
        {children}
      </MuiThemeProvider>
    </ThemeContext.Provider>
  )
}
```

`useThemeMode()` hook is in `src/core/config/useThemeMode.ts`.

Import: `import { ThemeProvider } from '@/core/config'`

---

## `shared/contexts/SnackbarContext.tsx`

Global toast notifications. All `show*` functions accept a plain string message.

```tsx
import { createContext, useContext, useState, useCallback } from 'react'
import type { ReactNode } from 'react'
import { Snackbar, Alert } from '@mui/material'
import type { AlertColor } from '@mui/material'

interface SnackbarContextType {
  showSnackbar: (message: string, severity?: AlertColor, duration?: number) => void
  showSuccess:  (message: string, duration?: number) => void
  showError:    (message: string, duration?: number) => void
  showWarning:  (message: string, duration?: number) => void
  showInfo:     (message: string, duration?: number) => void
  closeSnackbar: () => void
}

const SnackbarContext = createContext<SnackbarContextType | undefined>(undefined)

export function SnackbarProvider({ children }: { children: ReactNode }) {
  const [snackbar, setSnackbar] = useState({
    open: false, message: '', severity: 'info' as AlertColor, duration: 6000,
  })

  const showSnackbar = useCallback(
    (message: string, severity: AlertColor = 'info', duration = 6000) =>
      setSnackbar({ open: true, message, severity, duration }),
    []
  )

  const showSuccess = useCallback((msg: string, dur = 6000) => showSnackbar(msg, 'success', dur), [showSnackbar])
  const showError   = useCallback((msg: string, dur = 6000) => showSnackbar(msg, 'error',   dur), [showSnackbar])
  const showWarning = useCallback((msg: string, dur = 6000) => showSnackbar(msg, 'warning', dur), [showSnackbar])
  const showInfo    = useCallback((msg: string, dur = 6000) => showSnackbar(msg, 'info',    dur), [showSnackbar])
  const closeSnackbar = useCallback(() => setSnackbar((p) => ({ ...p, open: false })), [])

  return (
    <SnackbarContext.Provider value={{ showSnackbar, showSuccess, showError, showWarning, showInfo, closeSnackbar }}>
      {children}
      <Snackbar
        open={snackbar.open}
        autoHideDuration={snackbar.duration}
        onClose={(_, reason) => reason !== 'clickaway' && closeSnackbar()}
        anchorOrigin={{ vertical: 'top', horizontal: 'center' }}
      >
        <Alert onClose={closeSnackbar} severity={snackbar.severity} variant="filled" elevation={6} sx={{ width: '100%' }}>
          {snackbar.message}
        </Alert>
      </Snackbar>
    </SnackbarContext.Provider>
  )
}

export function useSnackbar(): SnackbarContextType {
  const ctx = useContext(SnackbarContext)
  if (!ctx) throw new Error('useSnackbar must be used within a SnackbarProvider')
  return ctx
}
```

Import: `import { useSnackbar, SnackbarProvider } from '@/shared/contexts'`

Usage:
```ts
const { showSuccess, showError } = useSnackbar()
showSuccess('Saved!')
showError('Upload failed')
```
