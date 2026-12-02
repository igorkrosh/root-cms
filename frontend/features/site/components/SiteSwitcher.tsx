"use client";

import { Popover } from "@heroui/react";
import { Globe } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";

import { useSites } from "../hooks";
import { siteIDFromPath } from "../model";

/** The current site at the top of the sidebar; the list is the real site API. */
export function SiteSwitcher() {
  const pathname = usePathname();
  const router = useRouter();
  const { data, error, isPending } = useSites();

  const sites = data?.items ?? [];
  const currentID = siteIDFromPath(pathname);
  const current = sites.find((site) => site.id === currentID) ?? sites[0];

  const subtitle = current?.host ?? (error ? "Sites unavailable" : "Create a site to start");

  return (
    <Popover>
      <Popover.Trigger
        aria-label="Site menu"
        className="flex w-full items-center gap-2 rounded-2xl px-2 py-1.5 text-left hover:bg-default"
      >
        <span
          aria-hidden
          className="flex size-8 shrink-0 items-center justify-center rounded-full bg-default text-foreground"
        >
          <Globe className="size-4 text-muted" />
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm text-foreground">
            {isPending ? "Loading…" : (current?.name ?? "No site yet")}
          </span>
          <span className="block truncate text-xs text-muted">{subtitle}</span>
        </span>
      </Popover.Trigger>

      <Popover.Content className="w-64" placement="bottom start">
        <Popover.Dialog className="flex flex-col gap-1 p-2">
          {sites.length === 0 ? (
            <p className="px-3 py-2 text-sm text-muted">No sites yet.</p>
          ) : (
            sites.map((site) => {
              const active = site.id === current?.id;

              return (
                <button
                  key={site.id}
                  className={
                    active
                      ? "flex items-center gap-3 rounded-xl bg-default px-3 py-2 text-left"
                      : "flex items-center gap-3 rounded-xl px-3 py-2 text-left hover:bg-default"
                  }
                  type="button"
                  onClick={() => router.push(`/sites/${site.id}`)}
                >
                  <Globe aria-hidden className="size-4 shrink-0 text-muted" />
                  <span className="flex min-w-0 flex-col">
                    <span className="truncate text-sm text-foreground">
                      {site.name}
                    </span>
                    <span className="truncate text-xs text-muted">{site.host}</span>
                  </span>
                </button>
              );
            })
          )}

          <Link
            className="rounded-xl px-3 py-2 text-sm text-muted hover:bg-default hover:text-foreground"
            href="/sites"
          >
            All sites
          </Link>
        </Popover.Dialog>
      </Popover.Content>
    </Popover>
  );
}
