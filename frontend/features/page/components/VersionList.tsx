"use client";

import { Button, Card, Modal, useOverlayState } from "@heroui/react";
import { Eye, GitBranch, History, Trash2, Upload } from "lucide-react";
import { useState } from "react";

import { FormError } from "@/shared/ui/FormError";

import { useCreatePreview, useDeleteVersion, usePageVersions, usePublishPage } from "../hooks";
import { pageErrorMessage, previewURL, type PageVersion } from "../model";

/** Versions of a page: preview, publish, start a draft from one, delete. */
export function VersionList({
  siteID,
  pageID,
  publishedVersionID,
  canWrite,
  canPublish,
  publicHost,
  onStart,
}: {
  siteID: string;
  pageID: string;
  publishedVersionID?: string | null;
  canWrite: boolean;
  canPublish: boolean;
  publicHost?: string;
  onStart: (version: PageVersion) => void;
}) {
  const { data, error, isPending } = usePageVersions(siteID, pageID);
  const publish = usePublishPage(siteID, pageID);
  const [actionError, setActionError] = useState<string | null>(null);

  function publishVersion(versionID: string) {
    setActionError(null);
    publish.mutate(versionID, {
      onError: (cause) =>
        setActionError(pageErrorMessage(cause, "Could not publish this version.")),
    });
  }

  return (
    <Card>
      <Card.Header>
        <Card.Title className="flex items-center gap-2">
          <History aria-hidden className="size-4" />
          Versions
        </Card.Title>
        <Card.Description>
          Immutable snapshots and published anchors. Drafts stay separate and
          are never listed here until you create a version.
        </Card.Description>
      </Card.Header>

      <Card.Content className="flex flex-col gap-3">
        {isPending ? (
          <p className="text-sm text-muted" role="status">
            Loading…
          </p>
        ) : null}
        {error ? (
          <FormError>Could not load the versions. Try again.</FormError>
        ) : null}

        <ul className="flex flex-col divide-y divide-border">
          {data?.items.map((version) => {
            const published = version.id === publishedVersionID;

            return (
              <li key={version.id} className="flex flex-col gap-2 py-3">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm font-medium text-foreground">
                    {version.title}
                  </span>
                  {published ? (
                    <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                      Published
                    </span>
                  ) : version.published_at ? (
                    <span className="rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted">
                      Was published
                    </span>
                  ) : null}
                  <span className="text-xs text-muted">
                    {version.actor_kind} · {formatDate(version.created_at)}
                  </span>
                </div>
                {version.message ? (
                  <p className="text-xs text-muted">{version.message}</p>
                ) : null}

                <div className="flex flex-wrap items-center gap-2">
                  <PreviewVersionButton
                    pageID={pageID}
                    publicHost={publicHost}
                    siteID={siteID}
                    versionID={version.id}
                  />
                  {canWrite ? (
                    <Button
                      size="sm"
                      variant="secondary"
                      onPress={() => onStart(version)}
                    >
                      <GitBranch aria-hidden className="size-4" />
                      Start from this version
                    </Button>
                  ) : null}
                  {canPublish && !published ? (
                    <Button
                      isDisabled={publish.isPending}
                      size="sm"
                      variant="ghost"
                      onPress={() => publishVersion(version.id)}
                    >
                      <Upload aria-hidden className="size-4" />
                      Publish this version
                    </Button>
                  ) : null}
                  {canPublish && !published ? (
                    <DeleteVersionButton
                      pageID={pageID}
                      siteID={siteID}
                      version={version}
                    />
                  ) : null}
                </div>
              </li>
            );
          })}
        </ul>

        <FormError>{actionError}</FormError>
        {data && data.items.length === 0 ? (
          <p className="text-sm text-muted">
            No versions yet. Create one from the draft when you want a checkpoint.
          </p>
        ) : null}
      </Card.Content>
    </Card>
  );
}

function PreviewVersionButton({
  siteID,
  pageID,
  versionID,
  publicHost,
}: {
  siteID: string;
  pageID: string;
  versionID: string;
  publicHost?: string;
}) {
  const preview = useCreatePreview(siteID, pageID);
  const [error, setError] = useState<string | null>(null);

  function open() {
    setError(null);
    const tab = window.open("", "_blank");

    preview.mutate(versionID, {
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

function DeleteVersionButton({
  siteID,
  pageID,
  version,
}: {
  siteID: string;
  pageID: string;
  version: PageVersion;
}) {
  const state = useOverlayState();
  const remove = useDeleteVersion(siteID, pageID);
  const [error, setError] = useState<string | null>(null);

  function handleDelete() {
    setError(null);
    remove.mutate(
      { versionID: version.id, confirm: true },
      {
        onSuccess: () => state.close(),
        onError: (cause) =>
          setError(
            pageErrorMessage(
              cause,
              "Could not delete the version. Publish another version first.",
            ),
          ),
      },
    );
  }

  return (
    <>
      <Button
        isIconOnly
        aria-label={`Delete version ${version.title}`}
        className="text-danger"
        size="sm"
        variant="ghost"
        onPress={state.open}
      >
        <Trash2 aria-hidden className="size-4" />
      </Button>

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Delete this version?</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                {version.published_at
                  ? "This version has been published before. Deleting it removes that anchor and any preview links to it."
                  : "The snapshot is removed; the draft and other versions stay."}
              </p>
            </Modal.Header>
            <Modal.Body>
              <FormError>{error}</FormError>
              <div className="flex justify-end gap-2">
                <Button slot="close" variant="secondary">
                  Cancel
                </Button>
                <Button
                  isDisabled={remove.isPending}
                  variant="danger"
                  onPress={handleDelete}
                >
                  {remove.isPending ? "Deleting…" : "Delete version"}
                </Button>
              </div>
            </Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </>
  );
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short",
});

function formatDate(value: string): string {
  return dateFormat.format(new Date(value));
}
