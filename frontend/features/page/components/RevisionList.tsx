"use client";

import { Button, Card } from "@heroui/react";
import { Eye, History, RotateCcw, Upload } from "lucide-react";
import { useState } from "react";

import { FormError } from "@/shared/ui/FormError";

import { useCreatePreview, usePageRevisions, usePublishPage } from "../hooks";
import { pageErrorMessage, previewURL, type PageRevision } from "../model";

/** The immutable history: load an old revision into the editor or publish it. */
export function RevisionList({
  siteID,
  pageID,
  publishedRevisionID,
  canWrite,
  canPublish,
  onLoad,
  publicHost,
}: {
  siteID: string;
  pageID: string;
  publishedRevisionID?: string | null;
  canWrite: boolean;
  canPublish: boolean;
  onLoad: (revision: PageRevision) => void;
  publicHost?: string;
}) {
  const { data, error, isPending } = usePageRevisions(siteID, pageID);
  const publish = usePublishPage(siteID, pageID);
  const [publishError, setPublishError] = useState<string | null>(null);

  function publishRevision(revisionID: string) {
    setPublishError(null);
    publish.mutate(revisionID, {
      onError: () => setPublishError("Could not publish this revision. Try again."),
    });
  }

  return (
    <Card>
      <Card.Header>
        <Card.Title className="flex items-center gap-2">
          <History aria-hidden className="size-4" />
          History
        </Card.Title>
        <Card.Description>
          Every save is an immutable revision. Publishing an older one is an
          instant rollback.
        </Card.Description>
      </Card.Header>

      <Card.Content className="flex flex-col gap-3">
        {isPending ? (
          <p className="text-sm text-muted" role="status">
            Loading…
          </p>
        ) : null}
        {error ? (
          <FormError>Could not load the revisions. Try again.</FormError>
        ) : null}

        <ul className="flex flex-col divide-y divide-border">
          {data?.items.map((revision) => {
            const published = revision.id === publishedRevisionID;

            return (
              <li key={revision.id} className="flex flex-col gap-2 py-3">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm font-medium text-foreground">
                    {revision.title}
                  </span>
                  {published ? (
                    <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                      Published
                    </span>
                  ) : null}
                  <span className="text-xs text-muted">
                    {revision.actor_kind} · {formatDate(revision.created_at)}
                  </span>
                </div>
                {revision.message ? (
                  <p className="text-xs text-muted">{revision.message}</p>
                ) : null}

                <div className="flex flex-wrap items-center gap-2">
                  <PreviewRevisionButton
                    pageID={pageID}
                    publicHost={publicHost}
                    revisionID={revision.id}
                    siteID={siteID}
                  />
                  {canWrite ? (
                    <Button size="sm" variant="secondary" onPress={() => onLoad(revision)}>
                      <RotateCcw aria-hidden className="size-4" />
                      Load into editor
                    </Button>
                  ) : null}
                  {canPublish && !published ? (
                    <Button
                      isDisabled={publish.isPending}
                      size="sm"
                      variant="ghost"
                      onPress={() => publishRevision(revision.id)}
                    >
                      <Upload aria-hidden className="size-4" />
                      Publish this revision
                    </Button>
                  ) : null}
                </div>
              </li>
            );
          })}
        </ul>

        <FormError>{publishError}</FormError>
      </Card.Content>
    </Card>
  );
}

/** Opens one saved revision in a short-lived preview tab. */
function PreviewRevisionButton({
  siteID,
  pageID,
  revisionID,
  publicHost,
}: {
  siteID: string;
  pageID: string;
  revisionID: string;
  publicHost?: string;
}) {
  const preview = useCreatePreview(siteID, pageID);
  const [error, setError] = useState<string | null>(null);

  function open() {
    setError(null);
    const tab = window.open("", "_blank");

    preview.mutate(revisionID, {
      onSuccess: (link) => {
        const url = previewURL(link, publicHost, window.location.port);
        if (tab) {
          tab.opener = null;
          tab.location.href = url;
          return;
        }
        window.open(url, "_blank", "noopener,noreferrer");
      },
      onError: (cause) => {
        tab?.close();
        setError(pageErrorMessage(cause, "Could not create a preview link."));
      },
    });
  }

  return (
    <span className="inline-flex flex-wrap items-center gap-2">
      <Button isDisabled={preview.isPending} size="sm" variant="ghost" onPress={open}>
        <Eye aria-hidden className="size-4" />
        Preview
      </Button>
      {error ? (
        <span className="text-xs text-danger" role="alert">
          {error}
        </span>
      ) : null}
    </span>
  );
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short",
});

function formatDate(value: string): string {
  return dateFormat.format(new Date(value));
}
