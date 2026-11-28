import * as React from 'react'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Dialog from '@mui/material/Dialog'
import Grid from '@mui/material/Grid'
import IconButton from '@mui/material/IconButton'
import Link from '@mui/material/Link'
import ListItemButton from '@mui/material/ListItemButton'
import ListItemText from '@mui/material/ListItemText'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'

const L = (_p: { to: string; children?: React.ReactNode }) => null

export const p01 = <Grid item xs={12} md={6} />
export const p02 = <Grid size={{ xs: 12, md: 6 }} />
export const p03 = <Stack alignItems="center" />
export const p04 = <Typography fontWeight={700} />
export const p05 = <Stack bgcolor="primary.main" />
export const p06 = <Stack sx={{ alignItems: 'center' }} />
export const p07 = <TextField InputProps={{}} />
export const p08 = <TextField inputProps={{}} />
export const p09 = <TextField slotProps={{ input: {}, htmlInput: {} }} />
export const p10 = <ListItemText primaryTypographyProps={{}} />
export const p11 = <ListItemText slotProps={{ primary: {} }} />
export const p12 = <IconButton component={L} to="/x" />
export const p13 = <Button component={L} to="/x" />
export const p14 = <ListItemButton component={L} to="/x" />
export const p15 = <Dialog open disableEscapeKeyDown />
export const p16 = <Box bgcolor="primary.main" />
export const p17 = <Box sx={{ bgcolor: 'primary.main' }} />
export const p18 = <Grid alignItems="center" />
export const p19 = <Button href="/x" />
export const p20 = <Typography color="primary.main" />
export const p21 = <Typography color="text.secondary" />
export const p22 = <Stack color="white" />
export const p23 = <Button color="primary.main" />
export const p24 = <Link color="primary.main" />
export const p25 = <Typography mb={2} />
export const p26 = <Stack mt={2} />
