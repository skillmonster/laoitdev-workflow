# Common Page Patterns

## Page Header

Standard page title + description + action button row:

```tsx
<Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 3 }}>
  <Box>
    <Typography variant="h4" component="h1" sx={{ fontWeight: 600, mb: 0.5 }}>
      {pageTitle}
    </Typography>
    <Typography variant="body2" sx={{ color: 'text.secondary' }}>
      {description}
    </Typography>
  </Box>
  <Button variant="contained" startIcon={<AddIcon />} onClick={handleCreate}>
    {t('common.create')}
  </Button>
</Box>
```

With back navigation:

```tsx
<Box sx={{ mb: 3, display: 'flex', alignItems: 'center', gap: 2 }}>
  <Button startIcon={<ArrowBackIcon />} onClick={() => window.history.back()}>
    {t('common.back')}
  </Button>
  <Typography variant="h4">{pageTitle}</Typography>
</Box>
```

---

## Detail Page Hero

Customer app and Self-serve only. Back office, Work tool and Official service use the plain page header instead: decorative shapes are not allowed there (`ui-design` `references/effects.md` section 2).

Full-width colored header with decorative background circles — used at the top of detail pages:

```tsx
<Paper
  elevation={0}
  sx={{
    bgcolor: 'primary.main',
    color: 'white',
    py: { xs: 2.5, md: 3.5 },
    px: { xs: 3, md: 4 },
    mx: { xs: -2, md: -4 },   // bleed beyond container padding
    borderRadius: 0,
    position: 'relative',
    overflow: 'hidden',
    '&::before': {
      content: '""', position: 'absolute', top: 0, right: 0,
      width: { xs: '120px', md: '250px' }, height: { xs: '120px', md: '250px' },
      bgcolor: 'rgba(255,255,255,0.05)', borderRadius: '50%',
      transform: 'translate(35%, -35%)',
    },
    '&::after': {
      content: '""', position: 'absolute', bottom: 0, left: '10%',
      width: { xs: '80px', md: '150px' }, height: { xs: '80px', md: '150px' },
      bgcolor: 'rgba(255,255,255,0.03)', borderRadius: '50%',
      transform: 'translate(-50%, 50%)',
    },
  }}
>
  <Typography variant="h4" sx={{ fontWeight: 700, position: 'relative' }}>
    {title}
  </Typography>
  <Typography variant="body1" sx={{ mt: 1, opacity: 0.9, position: 'relative' }}>
    {subtitle}
  </Typography>
</Paper>
```

---

## Card Grid — Detail Sections

Used to lay out `SectionCard` blocks in a responsive grid on detail pages:

```tsx
import { Container, Grid } from '@mui/material'
import { SectionCard, InfoRow } from '@/shared/components'

<Container maxWidth="xl" sx={{ mt: 4, mb: 4 }}>
  <Grid container spacing={3}>
    <Grid size={{ xs: 12, md: 6 }}>
      <SectionCard icon={<InfoIcon />} title={t('sections.basicInfo')}>
        <InfoRow label={t('fields.name')} value={item.name} />
        <InfoRow label={t('fields.status')} value={item.status} />
        <InfoRow label={t('fields.createdAt')} value={formatDate(item.createdAt)} />
      </SectionCard>
    </Grid>

    <Grid size={{ xs: 12, md: 6 }}>
      <SectionCard icon={<SettingsIcon />} title={t('sections.settings')}>
        <InfoRow label={t('fields.option')} value={item.option} />
      </SectionCard>
    </Grid>

    <Grid size={12}>
      <SectionCard icon={<DescriptionIcon />} title={t('sections.description')} rawChildren>
        <Typography variant="body1" sx={{ p: 2 }}>
          {item.description || '–'}
        </Typography>
      </SectionCard>
    </Grid>
  </Grid>
</Container>
```

---

## Sticky Footer Submit Bar

Used in full-page forms — stays at the bottom while scrolling:

```tsx
<Box
  sx={{
    position: 'sticky', bottom: 0,
    bgcolor: 'background.paper',
    borderTop: '1px solid', borderColor: 'divider',
    p: 2, mt: 3, mx: -2,
    zIndex: 1,
  }}
>
  <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} justifyContent="flex-end">
    <Button variant="outlined" onClick={() => navigate({ to: '..' })}>
      {t('common.cancel')}
    </Button>
    <Button variant="contained" type="submit" loading={mutation.isPending}>
      {t('common.save')}
    </Button>
  </Stack>
</Box>
```

---

## Empty State

When a list or section has no data:

```tsx
<Box
  sx={{
    display: 'flex', flexDirection: 'column', alignItems: 'center',
    py: 8, color: 'text.secondary',
  }}
>
  <InboxIcon sx={{ fontSize: 64, mb: 2, opacity: 0.3 }} />
  <Typography variant="h6" gutterBottom>{t('common.noData')}</Typography>
  <Typography variant="body2">{t('common.noDataDescription')}</Typography>
</Box>
```

---

## Loading State

```tsx
{isLoading ? (
  <Box sx={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: 400 }}>
    <CircularProgress />
  </Box>
) : (
  <YourContent />
)}
```

---

## Tab Layout

Used for detail pages with multiple content tabs (Overview, Settings, Media, etc.):

```tsx
<Box sx={{ borderBottom: 1, borderColor: 'divider', mb: 3 }}>
  <Tabs value={activeTab} onChange={(_, v) => setActiveTab(v)}>
    <Tab label={t('tabs.overview')} value="overview" />
    <Tab label={t('tabs.settings')} value="settings" />
    <Tab label={t('tabs.media')} value="media" />
  </Tabs>
</Box>

{activeTab === 'overview' && <OverviewPanel />}
{activeTab === 'settings' && <SettingsPanel />}
{activeTab === 'media' && <MediaPanel />}
```
