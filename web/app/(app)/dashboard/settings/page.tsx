import Link from "next/link"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"

export default function SettingsPage() {
  return (
    <div className="px-4 lg:px-6">
      <Card>
        <CardHeader>
          <CardTitle>Account settings are not built yet</CardTitle>
          <CardDescription>
            Changing your email, changing your password, and deleting the account arrive
            in the next scope. Sign out from the menu under your email in the sidebar.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Button variant="outline" render={<Link href="/dashboard" />}>
            Back to the overview
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}