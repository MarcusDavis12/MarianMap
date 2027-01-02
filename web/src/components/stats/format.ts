export const number = (value: number) => value.toLocaleString('en')

/** "France, Italy and Spain" */
export const list = (items: string[]) => new Intl.ListFormat('en-GB').format(items)

/** "15 August" */
export const dayName = (month: number, day: number) =>
  new Date(Date.UTC(2000, month - 1, day)).toLocaleDateString('en-GB', {
    day: 'numeric',
    month: 'long',
    timeZone: 'UTC',
  })

const TAKES_ARTICLE = new Set(['Netherlands', 'Philippines', 'United Kingdom', 'United States'])

/** A country as it reads inside a sentence: "the United States". */
export const inText = (country: string) =>
  TAKES_ARTICLE.has(country) ? `the ${country}` : country

export const capitalize = (text: string) => text.charAt(0).toUpperCase() + text.slice(1)
