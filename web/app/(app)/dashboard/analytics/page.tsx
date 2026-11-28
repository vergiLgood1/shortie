import Link from "next/link"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"

export default function AnalyticsPage() {
  return (
    <div className="px-4 lg:px-6">
      <Card>
        <CardHeader>
          <CardTitle>Per-link analytics is not built yet</CardTitle>
          <CardDescription>
            The overview shows totals for every link you own. A page per link, with
            referrers and countries, arrives in the next scope.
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