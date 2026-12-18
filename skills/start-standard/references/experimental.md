# Features that stay off by default

The docs mark these as experimental (or still in development). Their API can change. Do not enable one unless the user asks, and say once that it is experimental.

| Feature | Docs status | What was checked |
|---|---|---|
| Server Components (`rsc: { enabled: true }`, `@vitejs/plugin-rsc`, `renderServerComponent`, `createCompositeComponent`) | experimental until early v1 | Build and typecheck passed. A server-rendered component's markup was in the production HTML. A value read from `process.env` inside it was not in the HTML or in `dist/client`. Needs React 19 and Vite 8. Output adds `dist/server/rsc`. Slots, caching and `structuralSharing: false` with Query were not run. |
| Static server functions (`staticFunctionMiddleware`) | experimental | Not run. |
| Deferred Hydration (`<Hydrate when={...}>`) | experimental | Not run. |
| Early Hints (`onEarlyHints`) | experimental | Not run. Never send private or per-user links. |
| CDN asset rewriting (`transformAssets`) | experimental | Not run. Needs Vite `base: ''` so lazy chunks follow the CDN. |
| CSS inlining (`server.build.inlineCss`) | experimental | Not run. |
| `serverFns.generateFunctionId` | experimental, production build only | Used in a **probe build only** to get stable function URLs. The callback receives the name with the suffix `_createServerFn_handler`. Hashed ids are the default and keep file paths out of URLs. |
| Streaming policy (`ssr.streaming`, `shouldStream`) | experimental | Not run. |
| Vitest test-runner plugin (Start compiles test code per environment) | experimental, Vitest 5.1.1 or newer | Not run. Plain unit tests with Vitest do not need it. |
| OpenTelemetry | set up by hand | Out of scope of `structured-logging` unless the user asks. |
| Nitro (`nitro` 3.x beta) | beta package | Built and served; see `deploy.md`. |

Server Components change the rules of `start-server-functions` only in one way: the function that returns one is still a public endpoint and still needs authorization.
