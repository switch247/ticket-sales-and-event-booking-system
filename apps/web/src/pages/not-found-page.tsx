import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"

import { Button } from "@/components/ui/button"

export function NotFoundPage() {
  const { t } = useTranslation()
  return (
    <div className="container flex min-h-[60vh] flex-col items-center justify-center gap-4 text-center">
      <p className="text-sm font-medium text-primary">404</p>
      <h1 className="text-3xl font-bold">
        {t("notFound.title", { defaultValue: "Page not found" })}
      </h1>
      <p className="max-w-md text-muted-foreground">
        {t("notFound.desc", {
          defaultValue: "The page you are looking for does not exist or has moved.",
        })}
      </p>
      <Button asChild>
        <Link to="/">
          {t("notFound.backHome", { defaultValue: "Back home" })}
        </Link>
      </Button>
    </div>
  )
}
