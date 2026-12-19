import type { ReactNode } from 'react'

export function HighlightedText({ text, ranges }: { text: string; ranges: [number, number][] }) {
  const parts: ReactNode[] = []
  let offset = 0
  ranges.forEach(([start, end], index) => {
    if (start > offset) parts.push(text.slice(offset, start))
    parts.push(<mark key={index} className="rounded bg-amber-200 px-0.5 text-slate-900">{text.slice(start, end)}</mark>)
    offset = end
  })
  if (offset < text.length) parts.push(text.slice(offset))
  return <>{parts}</>
}
