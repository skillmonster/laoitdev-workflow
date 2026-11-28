# Designer: write Resolved stack when `00-brief.md` has none

If Resolved stack is missing, resolve it with the detection procedure in `frontend-standard`, reading that package's `package.json`, the workspace root `package.json` (dependencies are often hoisted into the root), and any `components.json`. If an installed major of a library is one the skills do not cover (for example MUI 5 or 6), write `unsupported by skills` next to it in Resolved stack and treat that library's skill rules as unverified. Write the stack at the top of `00-brief.md` in this form (one block per frontend role the feature touches, titled `Resolved stack (<role>):` when there are several):
   ```
   Resolved stack:
     framework: <e.g. React + Vite | Next.js> (<version>)
     ui: <MUI | shadcn> <version or style> (<companion packages and versions>)
     data: <TanStack Query/Form/Router versions, or "native">
     zod: <version>
     motion: <motion library and version (for example motion 14, tw-animate-css), or "CSS only">
   ```
