"use client";

import { Popover } from "@heroui/react";
import { Globe } from "lucide-react";

// shortcut: a fixed site until the sites API and site membership exist.
const CURRENT_SITE = { name: "Root CMS", host: "root-cms.localhost" };

/** The current site at the top of the sidebar; switching arrives with the API. */
export function SiteSwitcher() {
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
            {CURRENT_SITE.name}
          </span>
          <span className="block truncate text-xs text-muted">
            {CURRENT_SITE.host}
          </span>
        </span>
      </Popover.Trigger>

      <Popover.Content className="w-64" placement="bottom start">
        <Popover.Dialog className="flex flex-col gap-1 p-2">
          <div className="flex items-center gap-3 rounded-xl px-3 py-2">
            <Globe aria-hidden className="size-4 shrink-0 text-muted" />
            <span className="flex min-w-0 flex-col">
              <span className="truncate text-sm text-foreground">
                {CURRENT_SITE.name}
              </span>
              <span className="truncate text-xs text-muted">
                {CURRENT_SITE.host}
              </span>
            </span>
          </div>
          <p className="px-3 py-1 text-xs text-muted">Sites are coming</p>
        </Popover.Dialog>
      </Popover.Content>
    </Popover>
  );
}
