# Zod 4: nested and dynamic defaults

Read when a schema gives a default to a nested object, or a default that differs per parse. The choice between `.default()`, `.prefault()` and `.catch()` is in `SKILL.md`.

## Nested object defaults

`.default({})` on an object requires the **full** output object, which forces every inner default to be written twice. `.prefault({})` lets the inner schemas supply their own:

```ts
const ThemeSchema = z.object({
  primary: z.string().default('#7C4DFF'),
  mode: z.enum(['light', 'dark']).default('light'),
})

const ConfigSchema = z.object({
  theme: ThemeSchema.prefault({}),   // ✅ inner defaults apply — nothing duplicated
  name: z.string(),
})

ConfigSchema.parse({ name: 'a' })
// => { name: 'a', theme: { primary: '#7C4DFF', mode: 'light' } }
```

## Dynamic defaults

Pass a function when the value must differ per parse — it is called each time, not captured once:

```ts
id: z.uuid().default(() => crypto.randomUUID()),
createdAt: z.date().default(() => new Date()),
```
