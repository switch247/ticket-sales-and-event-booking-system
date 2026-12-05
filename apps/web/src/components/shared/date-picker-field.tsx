import { format, isValid, parse } from "date-fns"
import { CalendarDays, X } from "lucide-react"
import { useState } from "react"

import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import { cn } from "@/lib/utils"

type DatePickerFieldProps = {
  value?: string // YYYY-MM-DD
  onChange: (nextDate?: string) => void
  placeholder: string
  ariaLabel?: string
  className?: string
}

export function DatePickerField({
  value,
  onChange,
  placeholder,
  ariaLabel,
  className,
}: DatePickerFieldProps) {
  const [open, setOpen] = useState(false)
  const parsed = value ? parse(value, "yyyy-MM-dd", new Date()) : undefined
  const selected = parsed && isValid(parsed) ? parsed : undefined

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="outline"
          aria-label={ariaLabel ?? placeholder}
          className={cn(
            "h-10 justify-between gap-2 rounded-full px-3.5 text-xs font-normal",
            !selected && "text-muted-foreground",
            className,
          )}
        >
          <span className="inline-flex items-center gap-1.5 truncate">
            <CalendarDays className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            {selected ? format(selected, "MMM d, yyyy") : placeholder}
          </span>
          {selected ? (
            <X
              className="h-3.5 w-3.5 shrink-0 text-muted-foreground hover:text-foreground"
              onClick={(e) => {
                e.stopPropagation()
                onChange(undefined)
                setOpen(false)
              }}
            />
          ) : null}
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-auto p-0" align="start">
        <Calendar
          mode="single"
          selected={selected}
          onSelect={(day) => {
            onChange(day ? format(day, "yyyy-MM-dd") : undefined)
            setOpen(false)
          }}
        />
      </PopoverContent>
    </Popover>
  )
}
