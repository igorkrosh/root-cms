"use client";

import { Card } from "@heroui/react";

import { useSite } from "@/features/site";
import { ApiError } from "@/shared/api/client";

export default function Site({ siteID }: { siteID: string }) {
  const { data, error, isPending } = useSite(siteID);

  if (isPending) {
    return (
      <p className="text-sm text-muted" role="status">
        Loading…
      </p>
    );
  }

  if (error || !data) {
    return (
      <Card className="mx-auto w-full max-w-3xl">
        <Card.Header>
          <Card.Title>Site unavailable</Card.Title>
          <Card.Description>{siteError(error)}</Card.Description>
        </Card.Header>
      </Card>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <div className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight">{data.name}</h1>
        <p className="text-sm text-muted">{data.host}</p>
      </div>

      <Card>
        <Card.Header>
          <Card.Title>Pages are next</Card.Title>
          <Card.Description>
            The site exists. Pages, revisions and publishing arrive with the
            content model.
          </Card.Description>
        </Card.Header>
      </Card>
    </div>
  );
}

function siteError(error: unknown): string {
  if (error instanceof ApiError && error.status === 404) {
    return "The site does not exist or you are not a member of it.";
  }
  if (error instanceof ApiError) {
    return error.message;
  }

  return "Could not load the site. Try again.";
}
