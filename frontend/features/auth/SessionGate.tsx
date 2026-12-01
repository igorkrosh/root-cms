"use client";

import { Button, Card } from "@heroui/react";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";

import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

import { logout } from "./api";
import { useLogout, useSession } from "./hooks";
import { PERMISSION_ADMIN_ACCESS } from "./model";

/**
 * Holds the admin panel behind the session: no session goes back to the login
 * page, a session without `admin:access` gets "No access".
 */
export function SessionGate({ children }: { children: ReactNode }) {
  const { data, error, isPending, refetch } = useSession();
  const router = useRouter();
  const pathname = usePathname();
  const signOut = useLogout();

  const unauthorized = error instanceof ApiError && error.status === 401;

  useEffect(() => {
    if (!unauthorized) {
      return;
    }

    // The cookie is httpOnly: only the API can clear it.
    void logout().catch(() => {});
    router.replace(`/login?next=${encodeURIComponent(pathname)}`);
  }, [unauthorized, pathname, router]);

  if (isPending) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background">
        <p className="text-sm text-muted" role="status">
          Loading…
        </p>
      </div>
    );
  }

  if (unauthorized) {
    return null;
  }

  if (error || !data) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background p-6">
        <Card className="w-full max-w-sm">
          <Card.Header>
            <Card.Title>Root CMS</Card.Title>
            <Card.Description>
              The admin panel is unavailable.
            </Card.Description>
          </Card.Header>
          <Card.Content>
            <FormError>Could not reach the API. Try again.</FormError>
            <Button onPress={() => void refetch()}>Try again</Button>
          </Card.Content>
        </Card>
      </div>
    );
  }

  if (!data.permissions.includes(PERMISSION_ADMIN_ACCESS)) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background p-6">
        <Card className="w-full max-w-sm">
          <Card.Header>
            <Card.Title>No access</Card.Title>
            <Card.Description>
              This account cannot enter the admin panel.
            </Card.Description>
          </Card.Header>
          <Card.Content>
            <Button
              isDisabled={signOut.isPending}
              onPress={() =>
                signOut.mutate(undefined, {
                  onSuccess: () => router.replace("/login"),
                })
              }
              variant="secondary"
            >
              Sign out
            </Button>
          </Card.Content>
        </Card>
      </div>
    );
  }

  return <>{children}</>;
}
