"use client";

import { Card } from "@heroui/react";
import Link from "next/link";
import { useRouter } from "next/navigation";

import { useSession } from "@/features/auth";
import {
  CreateSiteButton,
  PERMISSION_SITE_MANAGE,
  useSites,
} from "@/features/site";
import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

export default function Sites() {
  const router = useRouter();
  const { data: session } = useSession();
  const { data, error, isPending } = useSites();

  const canManage = session?.permissions.includes(PERMISSION_SITE_MANAGE) ?? false;

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight">Sites</h1>
          <p className="text-sm text-muted">
            Every site has its own pages, media and domains.
          </p>
        </div>
        {canManage ? (
          <CreateSiteButton
            onCreated={(site) => router.push(`/sites/${site.id}`)}
          />
        ) : null}
      </div>

      {isPending ? (
        <p className="text-sm text-muted" role="status">
          Loading…
        </p>
      ) : null}

      {error ? <FormError>{sitesError(error)}</FormError> : null}

      {data && data.items.length === 0 ? (
        <Card>
          <Card.Header>
            <Card.Title>No sites yet</Card.Title>
            <Card.Description>
              Create the first site to start building pages.
            </Card.Description>
          </Card.Header>
        </Card>
      ) : null}

      <ul className="flex flex-col gap-3">
        {data?.items.map((site) => (
          <li key={site.id}>
            <Link className="block" href={`/sites/${site.id}`}>
              <Card className="transition-colors hover:bg-surface-secondary">
                <Card.Header>
                  <Card.Title>{site.name}</Card.Title>
                  <Card.Description>{site.host}</Card.Description>
                </Card.Header>
              </Card>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}

function sitesError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401) {
      return "Your session has expired. Sign in again.";
    }
    return error.message;
  }

  return "Could not load the sites. Try again.";
}
