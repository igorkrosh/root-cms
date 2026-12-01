"use client";

import { Button } from "@heroui/react";
import { useRouter } from "next/navigation";
import type { ReactNode } from "react";

import { SessionGate, useLogout, useSession } from "@/features/auth";

export default function AdminLayout({ children }: { children: ReactNode }) {
  return (
    <SessionGate>
      <div className="flex min-h-dvh flex-col bg-background">
        <AdminHeader />
        <main className="mx-auto w-full max-w-5xl flex-1 p-6">{children}</main>
      </div>
    </SessionGate>
  );
}

function AdminHeader() {
  const router = useRouter();
  const signOut = useLogout();
  const { data } = useSession();

  return (
    <header className="border-b border-border">
      <div className="mx-auto flex w-full max-w-5xl items-center justify-between gap-4 px-6 py-4">
        <span className="font-semibold tracking-tight">Root CMS</span>
        <div className="flex items-center gap-3">
          <span className="hidden text-sm text-muted sm:inline">
            {data?.user.email}
          </span>
          <Button
            isDisabled={signOut.isPending}
            onPress={() =>
              signOut.mutate(undefined, {
                onSuccess: () => router.replace("/login"),
              })
            }
            size="sm"
            variant="secondary"
          >
            Sign out
          </Button>
        </div>
      </div>
    </header>
  );
}
