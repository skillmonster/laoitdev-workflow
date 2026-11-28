# Reactivity — useSelector & form.Subscribe

TanStack Form does **not** re-render automatically on value changes. Opt in with one of these two APIs.

> `useSelector` replaced `useStore` as the recommended hook — same signature `(store, selector)`, same behavior. `useStore` still works (it's a deprecated alias) but new code should always use `useSelector`; if you see `useStore` in existing code, rename it on sight.

## Decision

| Need | Use |
|---|---|
| Value in `useEffect`, hooks, or component body | `useSelector(form.store, selector)` |
| Value only inside JSX, want isolated re-render | `form.Subscribe` |

**Always pass a selector to `useSelector`** — without it every form state change re-renders the whole component.

---

## `useSelector` — component body

```tsx
import { useSelector } from '@tanstack/react-form'

// Read a single field value
const couponType = useSelector(form.store, (s) => s.values.couponType)
const isSubmitting = useSelector(form.store, (s) => s.isSubmitting)

// Conditional render driven by watched value
const eventId = useSelector(form.store, (s) => s.values.eventId)
return (
  <>
    {couponType === 'PERCENTAGE' && (
      <form.AppField name="discountPercent">
        {(field) => <field.TextFieldNumber label={t('coupon.discountPercent')} />}
      </form.AppField>
    )}
  </>
)
```

### Cascade reset pattern

Reset dependent fields when a parent field changes:

```tsx
const eventId = useSelector(form.store, (s) => s.values.eventId)
const prevEventIdRef = useRef(eventId)

useEffect(() => {
  if (eventId !== prevEventIdRef.current) {
    prevEventIdRef.current = eventId
    form.setFieldValue('showtimeId', null)
    form.setFieldValue('ticketIds', [])
  }
}, [eventId, form])
```

### `useSelector` inside `withForm` sections

`useSelector` works inside `withForm` render functions. Access the same `form.store` as the parent:

```tsx
export const PricingSection = withForm({
  defaultValues: featureFormDefaults,
  render: function Render({ form }) {
    const pricingType = useSelector(form.store, (s) => s.values.pricingType)

    return (
      <form.AppForm>
        <form.AppField name="pricingType">
          {(field) => <field.Select label="Pricing Type" options={PRICING_OPTIONS} />}
        </form.AppField>

        {pricingType === 'TIERED' && (
          <form.AppField name="tierPrice">
            {(field) => <field.TextFieldNumber label="Tier Price" prefix="₭ " thousandSeparator />}
          </form.AppField>
        )}
      </form.AppForm>
    )
  },
})
```

---

## `form.Subscribe` — JSX only

`form.Subscribe` re-renders only its own subtree — more efficient when the reactive value is only needed inside JSX.

```tsx
{/* Conditional field — only the Subscribe block re-renders */}
<form.Subscribe selector={(s) => s.values.couponType}>
  {(couponType) => couponType === 'PERCENTAGE' && (
    <form.AppField name="discountPercent">
      {(field) => <field.TextFieldNumber label={t('coupon.discountPercent')} />}
    </form.AppField>
  )}
</form.Subscribe>

{/* Custom submit button with live submitting state */}
<form.Subscribe selector={(s) => s.isSubmitting}>
  {(isSubmitting) => (
    <Button type="submit" disabled={isSubmitting} variant="contained">
      {isSubmitting ? t('common.saving') : t('common.save')}
    </Button>
  )}
</form.Subscribe>

{/* Show derived summary */}
<form.Subscribe selector={(s) => s.values.items}>
  {(items) => (
    <Typography variant="body2" color="text.secondary">
      {items.length} item(s) — Total: ₭ {items.reduce((sum, i) => sum + i.price, 0).toLocaleString()}
    </Typography>
  )}
</form.Subscribe>
```
