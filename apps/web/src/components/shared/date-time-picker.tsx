import { format, isValid, parse } from "date-fns"
import { CalendarIcon, Clock } from "lucide-react"
import { useState } from "react"

import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import { cn } from "@/lib/utils"

type DateTimePickerProps = {
  id: string
  label: string
  value: string // YYYY-MM-DDTHH:mm
  onChange: (nextValue: string) => void
  required?: boolean
  minDate?: string
}

function parseDateValue(value: string): { date?: Date; time: string } {
  if (!value) return { date: undefined, time: "18:00" }
  const [datePart, timePart = "18:00"] = value.split("T")
  const parsed = parse(datePart, "yyyy-MM-dd", new Date())
  return {
    date: isValid(parsed) ? parsed : undefined,
    time: timePart.slice(0, 5) || "18:00",
  }
}

export function DateTimePicker({
  id,
  label,
  value,
  onChange,
  minDate,
}: DateTimePickerProps) {
  const [open, setOpen] = useState(false)
  const { date, time } = parseDateValue(value)
  const minParsed = minDate
    ? parse(minDate.slice(0, 10), "yyyy-MM-dd", new Date())
    : undefined

  function handleDaySelect(selected: Date | undefined) {
    if (!selected) {
      onChange("")
      return
    }
    const dateStr = format(selected, "yyyy-MM-dd")
    onChange(`${dateStr}T${time}`)
  }

  function handleTimeChange(nextTime: string) {
    const cleanTime = nextTime || "18:00"
    const baseDate = date ?? new Date()
    const dateStr = format(baseDate, "yyyy-MM-dd")
    onChange(`${dateStr}T${cleanTime}`)
  }

  return (
    <div className="space-y-2">
      <Label htmlFor={id}>{label}</Label>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            id={id}
            type="button"
            variant="outline"
            className={cn(
              "w-full min-w-0 justify-start overflow-hidden text-left font-normal",
              !date && "text-muted-foreground",
            )}
          >
            <CalendarIcon className="mr-2 h-4 w-4 shrink-0" />
            {date ? (
              <span className="truncate">
                {format(date, "MMM d, yyyy")} · {time}
              </span>
            ) : (
              <span className="truncate">Pick date &amp; time</span>
            )}
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-auto p-0" align="start">
          <Calendar
            mode="single"
            selected={date}
            onSelect={handleDaySelect}
            captionLayout="dropdown"
            disabled={
              minParsed && isValid(minParsed)
                ? { before: minParsed }
                : undefined
            }
          />
          <div className="flex items-center justify-between gap-2 border-t p-3">
            <div className="flex items-center gap-2 text-xs text-muted-foreground">
              <Clock className="h-3.5 w-3.5" />
              <span>Time</span>
            </div>
            <Input
              type="time"
              aria-label={`${label} time`}
              value={time}
              onChange={(e) => handleTimeChange(e.target.value)}
              className="h-8 w-32 text-xs"
            />
          </div>
        </PopoverContent>
      </Popover>
    </div>
  )
}
