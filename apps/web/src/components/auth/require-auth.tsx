import { useNavigate } from "@tanstack/react-router"
import { useEffect, type ReactNode } from "react"
import { ShieldAlert } from "lucide-react"

import { useAuth } from "@/app/auth-context"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import type { Role } from "@/lib/auth-api"

type RequireAuthProps = {
  children: ReactNode
  role?: Role | Role[]
}

export function RequireAuth({ children, role }: RequireAuthProps) {
  const { status, user } = useAuth()
  const navigate = useNavigate()

  useEffect(() => {
    if (status === "anonymous") {
      void navigate({ to: "/login" })
    }
  }, [status, navigate])

  if (status === "loading") {
    return (
      <div className="container space-y-4 py-16">
        <Skeleton className="h-8 w-52" />
        <Skeleton className="h-4 w-full max-w-xl" />
        <Skeleton className="h-40 w-full" />
      </div>
    )
  }

  if (!user) return null

  const roles = role ? (Array.isArray(role) ? role : [role]) : []
  if (roles.length > 0 && !roles.includes(user.role)) {
    return (
      <div className="container flex min-h-[60vh] flex-col items-center justify-center gap-4 text-center">
        <ShieldAlert className="h-10 w-10 text-destructive" />
        <h1 className="text-2xl font-semibold">Access denied</h1>
        <p className="max-w-md text-muted-foreground">
          Your account does not have permission to view this page.
        </p>
        <Button asChild>
          <a href="/dashboard">Back to dashboard</a>
        </Button>
      </div>
    )
  }

  return <>{children}</>
}
