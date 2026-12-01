import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { ResendVerificationButton } from "@/components/resend-verification"
import { requireSession } from "@/lib/session"

import {
  ChangePasswordForm,
  DeleteAccountDialog,
  SignOutAllButton,
} from "./account-forms"

export const metadata = { title: "Account" }

export default async function AccountPage() {
  const user = await requireSession()

  return (
    <div className="mx-auto flex w-full max-w-2xl flex-col gap-4 px-4 lg:px-6">
      <Card>
        <CardHeader>
          <CardTitle>Account</CardTitle>
          <CardDescription>The address you sign in with.</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-medium">{user.email}</span>
              {user.email_verified ? (
                <Badge variant="secondary">Verified</Badge>
              ) : (
                <Badge variant="outline">Email not verified</Badge>
              )}
            </div>
            {user.email_verified ? null : (
              <div className="flex flex-col gap-2">
                <p className="text-muted-foreground text-sm">
                  Confirm this address before you can create links.
                </p>
                <ResendVerificationButton />
              </div>
            )}
          </div>
        </CardContent>
      </Card>

      <ChangePasswordForm />
      <SignOutAllButton />

      <Card>
        <CardHeader>
          <CardTitle>Danger zone</CardTitle>
          <CardDescription>
            Deleting the account removes every link and every click with it. This cannot
            be undone.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <DeleteAccountDialog email={user.email} />
        </CardContent>
      </Card>
    </div>
  )
}
