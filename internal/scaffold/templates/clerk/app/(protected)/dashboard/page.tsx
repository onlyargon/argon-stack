import { currentUser } from "@clerk/nextjs/server"

export default async function DashboardPage() {
  const user = await currentUser()

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Dashboard</h1>
        <p className="text-muted-foreground">
          Welcome back{user?.firstName ? `, ${user.firstName}` : ""}.
        </p>
      </div>
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        <div className="rounded-xl border bg-card p-6">
          <h3 className="font-semibold">Get started</h3>
          <p className="mt-2 text-sm text-muted-foreground">
            Edit <code className="rounded bg-muted px-1 py-0.5 font-mono text-xs">app/(protected)/dashboard/page.tsx</code> to build your dashboard.
          </p>
        </div>
      </div>
    </div>
  )
}
