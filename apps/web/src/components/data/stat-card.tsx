import type { LucideIcon } from "lucide-react"

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

type StatCardProps = {
  label: string
  value: string | number
  hint?: string
  icon?: LucideIcon
  highlight?: boolean
}

export function StatCard({
  label,
  value,
  hint,
  icon: Icon,
  highlight = false,
}: StatCardProps) {
  return (
    <Card className="rounded-2xl">
      <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
        <CardDescription className="truncate text-xs font-medium">
          {label}
        </CardDescription>
        {Icon ? <Icon className="h-4 w-4 shrink-0 text-muted-foreground" /> : null}
      </CardHeader>
      <CardContent>
        <CardTitle
          className={`truncate font-display text-xl tabular-nums xl:text-2xl ${
            highlight ? "text-primary" : ""
          }`}
        >
          {value}
        </CardTitle>
        {hint ? (
          <p className="mt-1 truncate text-xs text-muted-foreground">{hint}</p>
        ) : null}
      </CardContent>
    </Card>
  )
}
