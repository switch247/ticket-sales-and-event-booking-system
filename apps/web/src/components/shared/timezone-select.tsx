import { useState } from "react"

import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { TIMEZONE_OPTIONS } from "@/lib/constants"

type TimezoneSelectProps = {
  id: string
  label: string
  value: string
  onChange: (nextValue: string) => void
}

export function TimezoneSelect({
  id,
  label,
  value,
  onChange,
}: TimezoneSelectProps) {
  const isPreset = TIMEZONE_OPTIONS.some((tz) => tz.value === value)
  const [customMode, setCustomMode] = useState(!isPreset && Boolean(value))

  const selectValue = customMode || (!isPreset && value) ? "__custom__" : value

  return (
    <div className="space-y-2">
      <Label htmlFor={id}>{label}</Label>
      <Select
        value={selectValue}
        onValueChange={(next) => {
          if (next === "__custom__") {
            setCustomMode(true)
          } else {
            setCustomMode(false)
            onChange(next)
          }
        }}
      >
        <SelectTrigger id={id}>
          <SelectValue placeholder="Select timezone" />
        </SelectTrigger>
        <SelectContent>
          {TIMEZONE_OPTIONS.map((tz) => (
            <SelectItem key={tz.value} value={tz.value}>
              {tz.label}
            </SelectItem>
          ))}
          <SelectItem value="__custom__">Custom IANA timezone…</SelectItem>
        </SelectContent>
      </Select>
      {customMode || (!isPreset && Boolean(value)) ? (
        <Input
          aria-label="Custom timezone"
          placeholder="e.g. America/Los_Angeles"
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
      ) : null}
    </div>
  )
}
