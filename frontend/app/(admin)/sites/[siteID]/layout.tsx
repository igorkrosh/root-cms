"use client";

import { Card } from "@heroui/react";
import { useParams } from "next/navigation";
import type { ReactNode } from "react";

import { useSite } from "@/features/site";
import { ApiError } from "@/shared/api/client";

export default function SiteLayout({ children }: { children: ReactNode }) {
  const params = useParams<{ siteID: string }>();
  const { error, isPending } = useSite(params.siteID);

  if (isPending) {
    return (
      <p className="text-sm text-muted" role="status">
        Loading…
      </p>
    );
  }

  if (error instanceof ApiError && error.status === 404) {
    return (
      <Card className="mx-auto w-full max-w-3xl">
        <Card.Header>
          <Card.Title>Site not found</Card.Title>
          <Card.Description>
            It does not exist or you are not a member of it.
          </Card.Description>
        </Card.Header>
      </Card>
    );
  }

  if (error) {
    return (
      <Card className="mx-auto w-full max-w-3xl">
        <Card.Header>
          <Card.Title>Site unavailable</Card.Title>
          <Card.Description>Could not load the site. Try again.</Card.Description>
        </Card.Header>
      </Card>
    );
  }

  return <>{children}</>;
}
