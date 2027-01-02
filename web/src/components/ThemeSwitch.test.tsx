import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { THEME_KEY } from '../theme'
import { ThemeSwitch } from './ThemeSwitch'

it('applies and remembers a theme, and forgets it for the system’s', async () => {
  const user = userEvent.setup()
  render(<ThemeSwitch />)
  const menu = screen.getByRole('combobox', { name: 'Theme' })
  expect(menu).toHaveValue('system')
  expect(document.documentElement).toHaveAttribute('data-theme', 'light')

  await user.selectOptions(menu, 'Dark')
  expect(menu).toHaveValue('dark')
  expect(document.documentElement).toHaveAttribute('data-theme', 'dark')
  expect(localStorage.getItem(THEME_KEY)).toBe('dark')

  await user.selectOptions(menu, 'System')
  expect(document.documentElement).toHaveAttribute('data-theme', 'light')
  expect(localStorage.getItem(THEME_KEY)).toBeNull()
})
