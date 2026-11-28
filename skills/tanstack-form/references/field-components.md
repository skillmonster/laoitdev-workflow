# Field Components — Usage Examples

All components are accessed via `field.ComponentName` inside `<form.AppField name="...">`.

---

## TextField

```tsx
{/* Plain text */}
<form.AppField name="title">
  {(field) => <field.TextField label={t('feature.title')} required />}
</form.AppField>

{/* Multiline */}
<form.AppField name="notes">
  {(field) => (
    <field.TextField label={t('feature.notes')} multiline rows={4} placeholder="Enter..." />
  )}
</form.AppField>

{/* Inline select — use when MenuItem children need custom rendering */}
<form.AppField name="status">
  {(field) => (
    <field.TextField label={t('feature.status')} select required>
      {STATUS_OPTIONS.map((opt) => (
        <MenuItem key={opt.value} value={opt.value}>{t(opt.label)}</MenuItem>
      ))}
    </field.TextField>
  )}
</form.AppField>
```

---

## TextFieldNumber

Uses `react-number-format` — install with `bun add react-number-format`.

```tsx
{/* Integer — default */}
<form.AppField name="stock">
  {(field) => <field.TextFieldNumber label="Stock" required />}
</form.AppField>

{/* Currency with thousands separator */}
<form.AppField name="price">
  {(field) => (
    <field.TextFieldNumber
      label="Price (LAK)"
      thousandSeparator
      prefix="₭ "
      min={0}
      required
    />
  )}
</form.AppField>

{/* Decimal */}
<form.AppField name="weight">
  {(field) => (
    <field.TextFieldNumber label="Weight (kg)" decimalScale={2} min={0} />
  )}
</form.AppField>
```

| Prop | Default | Description |
|---|---|---|
| `decimalScale` | `0` | Number of decimal places |
| `thousandSeparator` | `false` | Show `,` every 3 digits |
| `prefix` | — | Text before value (`"₭ "`, `"$"`) |
| `suffix` | — | Text after value (`" kg"`) |
| `allowNegative` | `false` | Allow negative values |
| `min` | — | Block values below this number |

---

## Select

Use for static option arrays. Use `field.TextField select` when `<MenuItem>` needs custom rendering.

```tsx
<form.AppField name="status">
  {(field) => (
    <field.Select
      label={t('feature.status')}
      options={STATUS_OPTIONS.map((opt) => ({ value: opt.value, label: t(opt.label) }))}
      clearable
    />
  )}
</form.AppField>
```

---

## Autocomplete

```tsx
{/* Single select */}
<form.AppField name="category_id">
  {(field) => (
    <field.Autocomplete
      label={t('feature.category')}
      options={categories}
      getOptionLabel={(opt) => opt.name}
      getOptionValue={(opt) => opt.id}
      multiple={false}
      loading={categoriesLoading}
      required
    />
  )}
</form.AppField>

{/* Multi-select — value is an array of IDs */}
<form.AppField name="categoryIds">
  {(field) => (
    <field.Autocomplete
      label={t('feature.categories')}
      options={categories}
      getOptionLabel={(opt) => `${opt.name.en} / ${opt.name.lo}`}
      getOptionValue={(opt) => opt.id}
      required
    />
  )}
</form.AppField>
```

---

## AutocompleteInfinite

```tsx
<form.AppField name="venue_id">
  {(field) => (
    <field.AutocompleteInfinite
      label={t('feature.venue')}
      useInfiniteQuery={useVenuesInfinite}
      getOptionLabel={(opt) => opt.name}
      getOptionValue={(opt) => opt.id}
    />
  )}
</form.AppField>
```

---

## DatePicker & DateTimePicker

```tsx
{/* Date only */}
<form.AppField name="startDate">
  {(field) => <field.DatePicker label={t('feature.startDate')} required />}
</form.AppField>

{/* Date + time */}
<form.AppField name="startDateTime">
  {(field) => <field.DateTimePicker label={t('feature.startDateTime')} required />}
</form.AppField>
```

---

## Checkbox

```tsx
<form.AppField name="isActive">
  {(field) => <field.Checkbox label={t('feature.isActive')} />}
</form.AppField>
```

---

## Switch

```tsx
<form.AppField name="isPublished">
  {(field) => <field.Switch label={t('feature.isPublished')} />}
</form.AppField>
```

---

## ImageUploadField

```tsx
<form.AppField name="imageUrl">
  {(field) => (
    <field.ImageUploadField
      label={t('feature.image')}
      compressionOptions={{ maxSizeMB: 2, maxWidthOrHeight: 1920, aspectRatio: 16 / 9 }}
    />
  )}
</form.AppField>
```

---

## RichTextEditor

```tsx
<form.AppField name="description.en">
  {(field) => <field.RichTextEditor label={t('feature.descriptionEn')} />}
</form.AppField>
```
