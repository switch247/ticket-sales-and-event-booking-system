import { useAuth } from "@/app/auth-context"
import { AccountSettings } from "@/components/account/account-settings"
import { OrganizerProfileCard } from "@/components/account/organizer-profile-card"

export function OrganizerMyAccountPage() {
  const { user } = useAuth()
  if (!user) return null

  return (
    <div className="max-w-3xl space-y-6">
      <AccountSettings />
      {user.role === "organizer" ? <OrganizerProfileCard /> : null}
    </div>
  )
}
