# Feature Architecture: React SPA on Vite (legacy variant)

Read this together with `SKILL.md` on an existing React SPA (Vite) project. Every passage below was moved here unchanged from the main file; the main file points to it. Also read `react-standard`.

---

## Core infrastructure line (top-level structure)

```
├── core/            # App-level infrastructure (HTTP client — Axios on Vite, ky on Next.js — queryClient, router, i18n, contexts)
```

## `services/` folder in the feature layout

```
    ├── services/
    │   ├── your-feature.service.ts    # Axios (Vite) / ky (Next.js) service object
    │   └── index.ts
```

## Build order, step 3

3. **`services/your-feature.service.ts`** — imports types + constants

## Layer connection: query-hook to API tail

```
useYourFeatures(params)
   ↓  queryFn calls service with signal
yourFeatureService.getAll(params, signal)
   ↓  axiosInstance.get(...) on Vite / serverKy.get(...).json() on Next.js
API response
```

## `services/your-feature.service.ts`
Object with async methods. Each takes an optional `signal?: AbortSignal` for cancellation.

> Shown below is the **Vite/Axios** shape. On Next.js the service uses `ky` instead (`serverKy`/`browserKy`, `searchParams` instead of `params`, `.json<T>()` instead of `.data`) — see `nextjs-server-actions` → `references/action-client.md`.

```ts
import { axiosInstance } from '@/core/api'

export const yourFeatureService = {
  async getAll(params?: YourFeatureFilterParams, signal?: AbortSignal) {
    const { data } = await axiosInstance.get<YourFeaturesResponse>(
      YOUR_FEATURE_ENDPOINTS.BASE, { params, signal }
    )
    return data
  },
  async getById(id: number, signal?: AbortSignal) {
    const { data } = await axiosInstance.get(YOUR_FEATURE_ENDPOINTS.DETAIL(id), { signal })
    return data
  },
}
```

## Checklist line

- [ ] `services/your-feature.service.ts` — getAll, getById, create, update, delete

## `constants/your-feature.constants.ts`: endpoint block

```ts
export const YOUR_FEATURE_ENDPOINTS = {
  BASE: '/v1/admin/your-features',
  DETAIL: (id: number) => `/v1/admin/your-features/${id}`,
} as const
```
