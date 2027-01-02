import { THEME_CHOICES, setThemeChoice, useThemeChoice, type ThemeChoice } from '../theme'
import './ThemeSwitch.css'

const OPTIONS: Record<ThemeChoice, { label: string; icon: string }> = {
  system: {
    label: 'System',
    icon: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18Zm0 2v14a7 7 0 0 1 0-14Z',
  },
  light: {
    label: 'Light',
    icon: 'M12 7a5 5 0 1 0 0 10 5 5 0 0 0 0-10ZM11 1h2v4h-2zM11 19h2v4h-2zM1 11h4v2H1zM19 11h4v2h-4zM4.9 3.5l2.8 2.8-1.4 1.4-2.8-2.8zM17.7 16.3l2.8 2.8-1.4 1.4-2.8-2.8zM3.5 19.1l2.8-2.8 1.4 1.4-2.8 2.8zM16.3 6.3l2.8-2.8 1.4 1.4-2.8 2.8z',
  },
  dark: { label: 'Dark', icon: 'M20 14.5A8.5 8.5 0 0 1 9.5 4 8.5 8.5 0 1 0 20 14.5Z' },
}

/** An icon over a native menu, which works the same by touch and keyboard. */
export function ThemeSwitch() {
  const choice = useThemeChoice()
  return (
    <div className="theme-switch" title={`Theme: ${OPTIONS[choice].label}`}>
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <path fillRule="evenodd" d={OPTIONS[choice].icon} />
      </svg>
      <select
        aria-label="Theme"
        value={choice}
        onChange={(event) => setThemeChoice(event.target.value as ThemeChoice)}
      >
        {THEME_CHOICES.map((name) => (
          <option key={name} value={name}>
            {OPTIONS[name].label}
          </option>
        ))}
      </select>
    </div>
  )
}
