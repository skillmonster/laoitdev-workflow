# First form in this project: bootstrap

Read this only when `src/shared/components/form/index.ts` is missing. It was moved out of `SKILL.md` unchanged.


`useAppForm`, `withForm`, `withFieldGroup`, and `form.FormGroup` aren't built into `@tanstack/react-form` — they're generated once by calling `createFormHookContexts()` and `createFormHook()`. Every composition pattern in this skill depends on that call already existing. Check whether `src/shared/components/form/index.ts` exists before writing any form:

- **Exists** → it's already wired, reuse it. Never recreate the `createFormHook` call from inside feature code.
- **Missing** → this is a first-time bootstrap for the project. Scaffold the skeleton below, then fill in `fieldComponents` one component at a time — detect the UI library via `frontend-standard` and follow that theme skill's "Initial Setup" section for the per-component implementations: `frontend-theme-mui/references/form-composition.md` or `frontend-theme-shadcn/references/form-composition.md`.

The context + hook wiring below is identical regardless of UI library — only the field component bodies (`AppTextField`, `AppSelect`, …) differ between MUI and shadcn:

```tsx
// src/shared/components/form/createAppForm.tsx
import { createFormHookContexts } from '@tanstack/react-form'

export const { fieldContext, formContext, useFieldContext, useFormContext } =
  createFormHookContexts()
```

```ts
// src/shared/components/form/hooks/useAppForm.ts
import { createFormHook } from '@tanstack/react-form'
import { fieldContext, formContext } from '../createAppForm'
import { AppTextField } from '../components/AppTextField'
import { AppSubmitButton } from '../components/AppSubmitButton'
// ...one import per field/form component you register below

export const { useAppForm, withForm, withFieldGroup, useTypedAppFormContext } = createFormHook({
  fieldContext,
  formContext,
  fieldComponents: {
    TextField: AppTextField,
    // ...register every field component here — one missing from this map
    // fails at runtime the first time `field.ComponentName` is called, not at compile time
  },
  formComponents: {
    SubmitButton: AppSubmitButton,
  },
})
```

```ts
// src/shared/components/form/index.ts
export { useAppForm, withForm, withFieldGroup, useTypedAppFormContext } from './hooks/useAppForm'
export { useFieldContext, useFormContext } from './createAppForm'
export { AppTextField } from './components/AppTextField'
// ...one export per component
```
