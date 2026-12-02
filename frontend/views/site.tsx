"use client";

import { Card } from "@heroui/react";
import { TriangleAlert } from "lucide-react";
import { useRouter } from "next/navigation";

import { useSession } from "@/features/auth";
import {
  DeleteSiteButton,
  DomainManager,
  EditSiteButton,
  PERMISSION_SITE_MANAGE,
  useSite,
} from "@/features/site";
import { ApiError } from "@/shared/api/client";

export default function Site({ siteID }: { siteID: string }) {
  const router = useRouter();
  const { data: session } = useSession();
  const { data, error, isPending } = useSite(siteID);

  const canManage = session?.permissions.includes(PERMISSION_SITE_MANAGE) ?? false;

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
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight">{data.name}</h1>
          <p className="text-sm text-muted">{data.host}</p>
        </div>
        {canManage ? <EditSiteButton site={data} /> : null}
      </div>

      <DomainManager site={data} canManage={canManage} />

      {canManage ? (
        <Card className="border border-danger/40 bg-danger/5">
          <Card.Header>
            <Card.Title className="flex items-center gap-2 text-danger">
              <TriangleAlert aria-hidden className="size-4" />
              Danger zone
            </Card.Title>
            <Card.Description>
              Deleting a site removes its domains and all content. This cannot be
              undone.
            </Card.Description>
          </Card.Header>
          <Card.Content>
            <DeleteSiteButton
              site={data}
              onDeleted={() => router.push("/sites")}
            />
          </Card.Content>
        </Card>
      ) : null}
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
