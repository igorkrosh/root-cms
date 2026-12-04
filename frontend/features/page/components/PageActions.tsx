"use client";

import { ExternalLink, Eye, EyeOff, Pencil } from "lucide-react";
import Link from "next/link";
import { useState } from "react";

import { useHidePage, usePublishPage } from "../hooks";
import type { Page } from "../model";
import { DeletePageButton } from "./DeletePageButton";

const iconClass =
  "inline-flex size-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-surface-secondary hover:text-foreground";

/** Row actions: edit, open publicly, hide or show, and delete. */
export function PageActions({
  siteID,
  page,
  publicHost,
}: {
  siteID: string;
  page: Page;
  publicHost?: string;
}) {
  const hide = useHidePage(siteID, page.id);
  const publish = usePublishPage(siteID, page.id);
  const [error, setError] = useState<string | null>(null);

  const editHref = `/sites/${siteID}/pages/${page.id}`;
  const publicHref =
    page.status === "published" && publicHost ? `https://${publicHost}${page.path}` : null;
  const canHide = page.status === "published";
  const canShow = page.status === "hidden" && page.published_version_id !== null;

  function hidePage() {
    setError(null);
    hide.mutate(undefined, {
      onError: () => setError("Could not hide the page."),
    });
  }

  function showPage() {
    setError(null);
    if (!page.published_version_id) {
      return;
    }
    publish.mutate(page.published_version_id, {
      onError: () => setError("Could not show the page."),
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
          aria-label={canHide ? `Hide ${page.path}` : `Show ${page.path}`}
          className={`${iconClass} disabled:pointer-events-none disabled:opacity-40`}
          disabled={(!canHide && !canShow) || hide.isPending || publish.isPending}
          type="button"
          onClick={canHide ? hidePage : showPage}
        >
          {canHide ? (
            <EyeOff aria-hidden className="size-4" />
          ) : (
            <Eye aria-hidden className="size-4" />
          )}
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
