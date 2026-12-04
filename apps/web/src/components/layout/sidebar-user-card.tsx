import { ShieldCheck } from "lucide-react"

import { Badge } from "@/components/ui/badge"

type SidebarUserCardProps = {
  name: string
  email: string
  roleLabel: string
  collapsed?: boolean
  tone?: "dark" | "light"
}

export function SidebarUserCard({
  name,
  email,
  roleLabel,
  collapsed = false,
  tone = "light",
}: SidebarUserCardProps) {
  const initial = name.slice(0, 1).toUpperCase() || "U"

  if (collapsed) {
    return (
      <div
        title={`${name} (${email}) · ${roleLabel}`}
        className={`mx-auto grid h-8 w-8 place-items-center rounded-full text-xs font-bold ${
          tone === "dark"
            ? "border border-white/15 bg-white/[0.06] text-white"
            : "bg-primary text-primary-foreground"
        }`}
      >
        {initial}
      </div>
    )
  }

  return (
    <div
      className={`rounded-xl border p-2.5 ${
        tone === "dark"
          ? "border-white/10 bg-white/[0.04] text-white"
          : "bg-muted/40"
      }`}
    >
      <div className="flex items-center gap-2.5">
        <span
          className={`grid h-8 w-8 shrink-0 place-items-center rounded-full text-xs font-bold ${
            tone === "dark"
              ? "bg-primary text-primary-foreground"
              : "bg-primary text-primary-foreground"
          }`}
        >
          {initial}
        </span>
        <div className="min-w-0 flex-1">
          <p className="truncate text-xs font-semibold leading-tight">{name}</p>
          <p
            className={`truncate text-[11px] leading-tight ${
              tone === "dark" ? "text-zinc-400" : "text-muted-foreground"
            }`}
          >
            {email}
          </p>
        </div>
      </div>
      <div
        className={`mt-2 flex items-center justify-between border-t pt-1.5 ${
          tone === "dark" ? "border-white/10" : ""
        }`}
      >
        <Badge className="rounded-full px-2 py-0 text-[10px] font-semibold capitalize">
          <ShieldCheck className="mr-1 h-2.5 w-2.5" />
          {roleLabel}
        </Badge>
      </div>
    </div>
  )
}
