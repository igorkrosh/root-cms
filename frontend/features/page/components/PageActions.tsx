"use client";

import { ExternalLink, EyeOff, Pencil } from "lucide-react";
import Link from "next/link";
import { useState } from "react";

import { useUnpublishPage } from "../hooks";
import type { Page } from "../model";
import { DeletePageButton } from "./DeletePageButton";

const iconClass =
  "inline-flex size-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-surface-secondary hover:text-foreground";

/** Row actions: edit, open publicly, hide and delete. */
export function PageActions({
  siteID,
  page,
  publicHost,
}: {
  siteID: string;
  page: Page;
  publicHost?: string;
}) {
  const unpublish = useUnpublishPage(siteID, page.id);
  const [error, setError] = useState<string | null>(null);

  const editHref = `/sites/${siteID}/pages/${page.id}`;
  const publicHref =
    page.published && publicHost ? `https://${publicHost}${page.path}` : null;

  function hide() {
    setError(null);
    unpublish.mutate(undefined, {
      onError: () => setError("Could not hide the page."),
    });
  }

  return (
    <div className="flex flex-col items-end gap-1">
      <div className="flex items-center gap-1">
        <Link aria-label={`Edit ${page.path}`} className={iconClass} href={editHref} title="Edit">
          <Pencil aria-hidden className="size-4" />
        </Link>

        {publicHref ? (
          <a
            aria-label={`Open ${page.path} in a new tab`}
            className={iconClass}
            href={publicHref}
            rel="noreferrer"
            target="_blank"
            title="Open in a new tab"
          >
            <ExternalLink aria-hidden className="size-4" />
          </a>
        ) : (
          <span
            aria-disabled="true"
            aria-label="Publish the page to open it"
            className={`${iconClass} cursor-not-allowed opacity-40 hover:bg-transparent`}
            title="Publish the page first"
          >
            <ExternalLink aria-hidden className="size-4" />
          </span>
        )}

        <button
          aria-label={page.published ? `Hide ${page.path}` : "The page is already hidden"}
          className={`${iconClass} disabled:pointer-events-none disabled:opacity-40`}
          disabled={!page.published || unpublish.isPending}
          type="button"
          onClick={hide}
        >
          <EyeOff aria-hidden className="size-4" />
        </button>

        <DeletePageButton iconOnly page={page} siteID={siteID} />
      </div>

      {error ? (
        <span className="text-xs text-danger" role="alert">
          {error}
        </span>
      ) : null}
    </div>
  );
}
