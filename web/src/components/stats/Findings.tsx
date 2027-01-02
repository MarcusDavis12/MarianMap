import { useId, useMemo, type ReactNode } from 'react'
import type { ApparitionProperties } from '../../api/types'
import { EMPTY_FILTERS, type Filters } from '../../filters/filters'
import {
  APPROVED,
  MARIAN_FEASTS,
  bursts,
  busiestPair,
  countryDecades,
  decades,
  feastDays,
  outcomes,
  type Burst,
} from '../../stats/insights'
import { computeStats, formatShare } from '../../stats/stats'
import { BarTable } from './BarTable'
import { ColumnChart } from './ColumnChart'
import { CountryDecadesChart } from './CountryDecadesChart'
import { DataTable } from './DataTable'
import { UnitChart } from './UnitChart'
import { capitalize, dayName, inText, list, number } from './format'

/** Fewer sites than this (the demo data, say) cannot support a finding. */
const MIN_SITES = 200
const MIN_DATED = 100
const FIRST_DECADE = 1800

interface FindingsProps {
  /** Every site in the dataset, whatever the filters. */
  sites: ApparitionProperties[]
  onExplore: (filters: Filters) => void
}

/** Patterns in the whole dataset. Every number in the text comes from the data. */
export function Findings({ sites, onExplore }: FindingsProps) {
  const headingId = useId()
  if (sites.length < MIN_SITES) return null
  return (
    <section className="findings" aria-labelledby={headingId}>
      <h3 id={headingId}>What the records show</h3>
      <p className="stats__intro">
        Patterns across all {number(sites.length)} reports in the dataset, whatever your filters.
      </p>
      <FeastFinding sites={sites} />
      <WavesFinding sites={sites} onExplore={onExplore} />
      <CentreFinding sites={sites} />
      <SurgeFinding sites={sites} onExplore={onExplore} />
      <RecognitionFinding sites={sites} onExplore={onExplore} />
    </section>
  )
}

interface FindingProps {
  title: string
  text: ReactNode
  /** What the reader should keep in mind. */
  note?: ReactNode
  onSee?: () => void
  children: ReactNode
}

function Finding({ title, text, note, onSee, children }: FindingProps) {
  const headingId = useId()
  return (
    <article className="finding" aria-labelledby={headingId}>
      <div className="finding__text">
        <h4 id={headingId}>{title}</h4>
        <p>{text}</p>
        {note && <p className="stats__note">{note}</p>}
        {onSee && (
          <button type="button" className="button button--secondary" onClick={onSee}>
            See on the map
          </button>
        )}
      </div>
      <div className="finding__chart">{children}</div>
    </article>
  )
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

function FeastFinding({ sites }: Pick<FindingsProps, 'sites'>) {
  const { dated, days, feasts, onFeasts, ratio } = useMemo(() => feastDays(sites), [sites])
  if (dated < MIN_DATED || ratio < 1.5) return null

  const columns = days.map(({ month, day, count, feast }, key) => ({
    key,
    month,
    day,
    count,
    feast,
    quiet: feast === null,
    // Mid-month, so the name sits under its month.
    tick: day === 15 ? MONTHS[month - 1] : undefined,
    minor: month % 3 !== 2,
  }))
  const top = feasts[0]
  return (
    <Finding
      title="Reports gather on Marian feast days"
      text={
        <>
          {number(onFeasts)} of the {number(dated)} reports with an exact date began on one of{' '}
          {MARIAN_FEASTS.length} Marian feasts, {ratio.toFixed(1)} times what an even spread over the
          year would give. {dayName(top.month, top.day)}, the {top.name}, leads with {top.count}.
        </>
      }
      note={`The other ${number(sites.length - dated)} reports give no day. Feasts that commemorate an apparition, such as Our Lady of Lourdes, are not counted.`}
    >
      <ColumnChart
        columns={columns}
        label="Reports by day of the year, with Marian feasts marked"
        initial={columns.find((c) => c.month === top.month && c.day === top.day)!}
        dense
        describe={({ month, day, count, feast }) => (
          <>
            <strong>{count}</strong> on {dayName(month, day)}
            {feast && `, ${feast}`}
          </>
        )}
      />
      <DataTable
        headings={['Feast', 'Date', 'Reports', 'Against an even spread']}
        rows={feasts.map((feast) => [
          feast.name,
          dayName(feast.month, feast.day),
          feast.count,
          `${feast.ratio.toFixed(1)}×`,
        ])}
      />
    </Finding>
  )
}

function WavesFinding({ sites, onExplore }: FindingsProps) {
  const waves = useMemo(() => bursts(sites), [sites])
  if (waves.length < 3) return null

  const largest = waves[0]
  const share = (wave: Burst) => wave.count / wave.yearTotal
  const sharpest = waves.slice(1).reduce((best, wave) => (share(wave) > share(best) ? wave : best))
  return (
    <Finding
      title="They come in waves, one country at a time"
      text={
        <>
          {capitalize(inText(largest.country))} had {largest.count} of the {largest.yearTotal} reports that began in{' '}
          {largest.year}. {capitalize(inText(sharpest.country))} had {sharpest.count} of the {sharpest.yearTotal} in{' '}
          {sharpest.year}.
        </>
      }
      note="Choose a year to see it on the map, along with any longer-running sites still active then."
    >
      <BarTable
        title="Most reports in one country and year"
        nameHeading="Country and year"
        shareHeading="Of that year"
        rows={waves.map((wave) => {
          const { country, countryCode, year, count, yearTotal } = wave
          return {
            key: `${country}-${year}`,
            name: `${country}, ${year}`,
            count,
            share: formatShare(count, yearTotal),
            onSelect: countryCode
              ? () =>
                  onExplore({ ...EMPTY_FILTERS, countries: [countryCode], from: year, to: year })
              : undefined,
          }
        })}
      />
    </Finding>
  )
}

function CentreFinding({ sites }: Pick<FindingsProps, 'sites'>) {
  const countries = useMemo(() => countryDecades(sites, { from: FIRST_DECADE }), [sites])
  if (countries.length < 3) return null

  const peaks = countries
    .toSorted((a, b) => a.peak.start - b.peak.start)
    .map(({ country, peak }) => `${inText(country)} in the ${peak.start}s`)
  return (
    <Finding
      title="The centre keeps moving"
      text={`The ${countries.length} countries with the most reports since ${FIRST_DECADE} peak at different times: ${list(peaks)}.`}
      note="All charts share one scale."
    >
      <CountryDecadesChart countries={countries} />
    </Finding>
  )
}

function SurgeFinding({ sites, onExplore }: FindingsProps) {
  const series = useMemo(() => decades(sites, FIRST_DECADE), [sites])
  const pair = busiestPair(series)
  if (pair === null) return null

  const second = pair.start + 10
  const columns = series.map(({ start, count }) => ({
    key: start,
    count,
    quiet: start !== pair.start && start !== second,
    tick: start % 20 === 0 ? String(start) : undefined,
    minor: start % 100 !== 0,
  }))
  return (
    <Finding
      title={`Two decades hold ${formatShare(pair.count, sites.length)} of all reports`}
      text={`${number(pair.count)} of ${number(sites.length)} reports began in the ${pair.start}s and ${second}s.`}
      note="Counts follow what the source has recorded. Older reports are less likely to have survived, and the fall in the latest decades may reflect gaps in the list rather than fewer reports."
      onSee={() => onExplore({ ...EMPTY_FILTERS, from: pair.start, to: second + 9 })}
    >
      <ColumnChart
        columns={columns}
        label={`Reports by decade since ${FIRST_DECADE}`}
        initial={columns.reduce((best, column) => (column.count > best.count ? column : best))}
        describe={({ key, count }) => (
          <>
            <strong>{number(count)}</strong> in the {key}s
          </>
        )}
      />
      <DataTable
        headings={['Decade', 'Reports']}
        rows={series.map(({ start, count }) => [`${start}s`, count])}
      />
    </Finding>
  )
}

function RecognitionFinding({ sites, onExplore }: FindingsProps) {
  const { total, approved, negative, undecided } = useMemo(() => outcomes(sites), [sites])
  const { statuses } = useMemo(
    () => computeStats(sites.map((properties) => ({ properties }))),
    [sites],
  )
  if (approved === 0) return null
  return (
    <Finding
      title={`Only about 1 report in ${Math.round(total / approved)} has been approved`}
      text={`${number(approved)} of ${number(total)} have approval from the Vatican or a local bishop, or for faith expression. ${number(negative)} were judged negatively, and for ${number(undecided)} no decision is recorded.`}
      note="The source gives no status for most reports before 1900, so some of those without a decision may have had one."
      onSee={() => onExplore({ ...EMPTY_FILTERS, statuses: [...APPROVED] })}
    >
      <UnitChart statuses={statuses} />
      <p className="stats__note">Each square is one report.</p>
    </Finding>
  )
}
