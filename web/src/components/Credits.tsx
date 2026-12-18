/** Attribution for the data and map sources. */
export function Credits() {
  return (
    <footer className="credits">
      <p>
        Apparition data from{' '}
        <a href="https://miraclehunter.com/marian_apparitions/index.html" target="_blank" rel="noopener">
          The Miracle Hunter
        </a>
        , used with credit. Every site links back to its source page.
      </p>
      <p>
        Map data ©{' '}
        <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">
          OpenStreetMap contributors
        </a>
        , tiles by{' '}
        <a href="https://openfreemap.org/" target="_blank" rel="noopener">
          OpenFreeMap
        </a>
        .
      </p>
    </footer>
  )
}
