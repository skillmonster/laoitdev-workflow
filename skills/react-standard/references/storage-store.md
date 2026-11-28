# Storage Utility

## `shared/utils/storage.util.ts` — `storageCache`

A singleton `StorageCache` class. Always use the exported `storageCache` instance — never instantiate `StorageCache` directly.

```ts
export const storageCache = StorageCache.getInstance()
```

Import: `import { storageCache } from '@/shared/utils'`

### API

| Method | Signature | Notes |
|---|---|---|
| `get<T>` | `(key: string) => T \| null` | `JSON.parse`; `null` when the key is missing or the value does not parse |
| `set<T>` | `(key: string, value: T) => void` | Always `JSON.stringify`, strings included: a token typed `1e3` or `true` must come back as a string, which raw storage plus a parsing `get` breaks |
| `delete` | `(key: string) => void` | Removes key |
| `has` | `(key: string) => boolean` | Checks key existence |
| `clear` | `() => void` | Clears all localStorage |
| `keys` | `() => string[]` | Returns all localStorage keys |

Usage:
```ts
import { storageCache } from '@/shared/utils'
import { STORAGE_KEYS } from '@/shared/constants'

storageCache.get<string>(STORAGE_KEYS.ACCESS_TOKEN)
storageCache.set(STORAGE_KEYS.ACCESS_TOKEN, token)
storageCache.delete(STORAGE_KEYS.ACCESS_TOKEN)
storageCache.has(STORAGE_KEYS.ACCESS_TOKEN)
```

---

## `shared/constants/api.constants.ts` — `STORAGE_KEYS`

Centralised key registry. Always use `STORAGE_KEYS` — never pass raw string literals to `storageCache`.

```ts
export const STORAGE_KEYS = {
  ACCESS_TOKEN:  'accessToken',
  REFRESH_TOKEN: 'refreshToken',
  USER:          'user',
  LANGUAGE:      'i18nextLng',
} as const
```

Import: `import { STORAGE_KEYS } from '@/shared/constants'`

To add a new key, append to `STORAGE_KEYS` in `api.constants.ts` — do not use raw strings anywhere.
