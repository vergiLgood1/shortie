export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <main className="flex min-h-svh flex-col items-center justify-center gap-6 p-6">
      <div className="flex w-full max-w-sm flex-col gap-6">
        <div className="flex flex-col gap-1">
          <p className="text-sm font-medium tracking-wide text-muted-foreground uppercase">
            Shortie
          </p>
          <p className="text-muted-foreground text-sm">
            Short links with the clicks that come back.
          </p>
        </div>
        {children}
      </div>
    </main>
  )
}