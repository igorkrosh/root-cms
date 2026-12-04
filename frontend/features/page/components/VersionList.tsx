"use client";

import { Button, Card, Modal, useOverlayState } from "@heroui/react";
import { Eye, GitBranch, History, Pencil, Trash2, Upload } from "lucide-react";
import { useState } from "react";

import { FormError } from "@/shared/ui/FormError";

import {
  useCreatePreview,
  useCreateVersion,
  useDeleteVersion,
  usePageVersions,
  usePublishPage,
} from "../hooks";
import { pageErrorMessage, previewURL, type PageStatus, type PageVersion } from "../model";
import { CreateVersionButton } from "./CreateVersionButton";

/** Versions of a page: edit, fork, preview, publish and delete. */
export function VersionList({
  siteID,
  pageID,
  pageStatus,
  publishedVersionID,
  activeVersionID,
  canWrite,
  canPublish,
  publicHost,
  onSelect,
}: {
  siteID: string;
  pageID: string;
  pageStatus: PageStatus;
  publishedVersionID?: string | null;
  activeVersionID: string;
  canWrite: boolean;
  canPublish: boolean;
  publicHost?: string;
  onSelect: (version: PageVersion) => void;
}) {
  const { data, error, isPending } = usePageVersions(siteID, pageID);
  const publish = usePublishPage(siteID, pageID);
  const fork = useCreateVersion(siteID, pageID);
  const [actionError, setActionError] = useState<string | null>(null);

  function publishVersion(versionID: string) {
    setActionError(null);
    publish.mutate(versionID, {
      onError: (cause) =>
        setActionError(pageErrorMessage(cause, "Could not publish this version.")),
    });
  }

  function forkVersion(version: PageVersion) {
    setActionError(null);
    fork.mutate(
      {
        from_version_id: version.id,
        name: `Fork of ${version.name || version.title}`,
      },
      {
        onSuccess: onSelect,
        onError: (cause) =>
          setActionError(pageErrorMessage(cause, "Could not fork this version.")),
      },
    );
  }

  return (
    <Card>
      <Card.Header>
        <Card.Title className="flex items-center gap-2">
          <History aria-hidden className="size-4" />
          Versions
        </Card.Title>
        <Card.Description>
          Every version is editable and shared with the site team. The page
          rolls out one of them; forking copies content into a new version.
        </Card.Description>
      </Card.Header>

      <Card.Content className="flex flex-col gap-3">
        {canWrite ? (
          <div>
            <CreateVersionButton pageID={pageID} siteID={siteID} onCreated={onSelect} />
          </div>
        ) : null}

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
            const live = version.id === publishedVersionID;
            const active = version.id === activeVersionID;

            return (
              <li key={version.id} className="flex flex-col gap-2 py-3">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm font-medium text-foreground">
                    {version.name || "Untitled version"}
                  </span>
                  {active ? (
                    <span className="rounded-full bg-accent-soft px-2 py-0.5 text-xs font-medium text-accent-soft-foreground">
                      Editing
                    </span>
                  ) : null}
                  {live ? (
                    <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                      {pageStatus === "hidden" ? "Last live" : "Live"}
                    </span>
                  ) : null}
                  <span className="text-xs text-muted">
                    {version.title} · {version.actor_kind} ·{" "}
                    {formatDate(version.updated_at)}
                  </span>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  {active ? null : (
                    <Button size="sm" variant="secondary" onPress={() => onSelect(version)}>
                      <Pencil aria-hidden className="size-4" />
                      Edit this version
                    </Button>
                  )}
                  <PreviewVersionButton
                    pageID={pageID}
                    publicHost={publicHost}
                    siteID={siteID}
                    versionID={version.id}
                  />
                  {canWrite ? (
                    <Button
                      isDisabled={fork.isPending}
                      size="sm"
                      variant="ghost"
                      onPress={() => forkVersion(version)}
                    >
                      <GitBranch aria-hidden className="size-4" />
                      Fork
                    </Button>
                  ) : null}
                  {canPublish && !live ? (
                    <Button
                      isDisabled={publish.isPending}
                      size="sm"
                      variant="ghost"
                      onPress={() => publishVersion(version.id)}
                    >
                      <Upload aria-hidden className="size-4" />
                      Roll out
                    </Button>
                  ) : null}
                  {canPublish && !live ? (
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
            No versions yet. Create one to start editing.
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
    remove.mutate(version.id, {
      onSuccess: () => state.close(),
      onError: (cause) =>
        setError(pageErrorMessage(cause, "Could not delete the version.")),
    });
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
                The version and its content are removed permanently. Preview
                links to it stop working. The page stays on the live version.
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
