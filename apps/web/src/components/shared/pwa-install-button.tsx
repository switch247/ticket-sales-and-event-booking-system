import { CheckCircle2, Download } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { usePwaInstall } from "@/hooks/use-pwa-install"

type PwaInstallButtonProps = {
  label?: string
  variant?: "default" | "outline" | "secondary"
  size?: "sm" | "default"
  className?: string
}

export function PwaInstallButton({
  label = "Install App",
  variant = "outline",
  size = "sm",
  className,
}: PwaInstallButtonProps) {
  const { canPrompt, isInstalled, promptInstall } = usePwaInstall()

  if (isInstalled) {
    return (
      <span className="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-3 py-1 text-xs font-medium text-emerald-700 dark:text-emerald-300">
        <CheckCircle2 className="h-3.5 w-3.5" />
        App Installed
      </span>
    )
  }

  async function handleClick() {
    const res = await promptInstall()
    if (res === "accepted") {
      toast.success("TicketFlow installed! You can now launch it from your home screen.")
    } else if (res === "manual") {
      toast.info(
        canPrompt
          ? "Installation dismissed."
          : "To install: open your browser menu and select 'Install App' or 'Add to Home Screen'.",
      )
    }
  }

  return (
    <Button
      type="button"
      variant={variant}
      size={size}
      className={className ?? "rounded-full"}
      onClick={() => void handleClick()}
    >
      <Download className="h-3.5 w-3.5" />
      {label}
    </Button>
  )
}
