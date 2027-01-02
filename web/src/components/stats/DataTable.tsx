interface DataTableProps {
  headings: string[]
  /** The first cell of each row names it. */
  rows: (string | number)[][]
}

/** The same numbers as a chart, folded away until asked for. */
export function DataTable({ headings, rows }: DataTableProps) {
  return (
    <details className="stats__table">
      <summary>Show as a table</summary>
      <div className="stats__scroll">
        <table>
          <thead>
            <tr>
              {headings.map((heading) => (
                <th key={heading} scope="col">
                  {heading}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map(([name, ...cells]) => (
              <tr key={name}>
                <th scope="row">{name}</th>
                {cells.map((cell, index) => (
                  <td key={headings[index + 1]}>{cell}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  )
}
