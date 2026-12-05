import { useState } from "react"

import { cn } from "@/lib/utils"

type PriceRangeSliderProps = {
  min?: number
  max?: number
  step?: number
  value: [number, number]
  onCommit: (next: [number, number]) => void
  currencyLabel?: string
  className?: string
}

export function PriceRangeSlider({
  min = 0,
  max = 10000,
  step = 50,
  value,
  onCommit,
  currencyLabel = "ETB",
  className,
}: PriceRangeSliderProps) {
  const [draft, setDraft] = useState<[number, number] | null>(null)
  const [low, high] = draft ?? value

  const span = Math.max(1, max - min)
  const leftPct = Math.min(100, Math.max(0, ((low - min) / span) * 100))
  const rightPct = Math.min(100, Math.max(0, ((high - min) / span) * 100))

  function commitCurrent(next?: [number, number]) {
    const target = next ?? draft
    if (!target) return
    setDraft(null)
    onCommit(target)
  }

  return (
    <div className={cn("flex flex-col gap-2", className)}>
      <div className="flex items-center justify-between gap-3 text-xs">
        <span className="font-medium text-muted-foreground">Price Range</span>
        <span className="rounded-full bg-muted px-2.5 py-0.5 font-mono text-[11px] font-semibold text-foreground">
          {low === min && high === max
            ? "Any price"
            : `${low.toLocaleString()} – ${high >= max ? `${max.toLocaleString()}+` : high.toLocaleString()} ${currencyLabel}`}
        </span>
      </div>

      <div className="relative flex h-6 items-center select-none">
        <div className="relative h-1.5 w-full rounded-full bg-muted">
          <div
            className="absolute h-full rounded-full bg-primary transition-[left,width] duration-75"
            style={{
              left: `${leftPct}%`,
              width: `${Math.max(0, rightPct - leftPct)}%`,
            }}
          />
        </div>

        <input
          type="range"
          aria-label="Minimum price"
          min={min}
          max={max}
          step={step}
          value={low}
          onChange={(e) => {
            const nextLow = Math.min(Number(e.target.value), high - step)
            setDraft([Math.max(min, nextLow), high])
          }}
          onPointerUp={() => commitCurrent()}
          onKeyUp={() => commitCurrent()}
          onBlur={() => commitCurrent()}
          className="pointer-events-none absolute inset-0 h-full w-full appearance-none bg-transparent [&::-moz-range-thumb]:pointer-events-auto [&::-moz-range-thumb]:h-4 [&::-moz-range-thumb]:w-4 [&::-moz-range-thumb]:cursor-grab [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border-2 [&::-moz-range-thumb]:border-primary [&::-moz-range-thumb]:bg-background [&::-moz-range-thumb]:shadow-sm active:[&::-moz-range-thumb]:cursor-grabbing [&::-webkit-slider-thumb]:pointer-events-auto [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:cursor-grab [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:border-2 [&::-webkit-slider-thumb]:border-primary [&::-webkit-slider-thumb]:bg-background [&::-webkit-slider-thumb]:shadow-sm [&::-webkit-slider-thumb]:transition-transform hover:[&::-webkit-slider-thumb]:scale-110 active:[&::-webkit-slider-thumb]:cursor-grabbing"
        />

        <input
          type="range"
          aria-label="Maximum price"
          min={min}
          max={max}
          step={step}
          value={high}
          onChange={(e) => {
            const nextHigh = Math.max(Number(e.target.value), low + step)
            setDraft([low, Math.min(max, nextHigh)])
          }}
          onPointerUp={() => commitCurrent()}
          onKeyUp={() => commitCurrent()}
          onBlur={() => commitCurrent()}
          className="pointer-events-none absolute inset-0 h-full w-full appearance-none bg-transparent [&::-moz-range-thumb]:pointer-events-auto [&::-moz-range-thumb]:h-4 [&::-moz-range-thumb]:w-4 [&::-moz-range-thumb]:cursor-grab [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border-2 [&::-moz-range-thumb]:border-primary [&::-moz-range-thumb]:bg-background [&::-moz-range-thumb]:shadow-sm active:[&::-moz-range-thumb]:cursor-grabbing [&::-webkit-slider-thumb]:pointer-events-auto [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:cursor-grab [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:border-2 [&::-webkit-slider-thumb]:border-primary [&::-webkit-slider-thumb]:bg-background [&::-webkit-slider-thumb]:shadow-sm [&::-webkit-slider-thumb]:transition-transform hover:[&::-webkit-slider-thumb]:scale-110 active:[&::-webkit-slider-thumb]:cursor-grabbing"
        />
      </div>
    </div>
  )
}
