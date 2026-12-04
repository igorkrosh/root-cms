"use client";

import {
  Button,
  Modal,
  Pagination,
  Table,
  Tooltip,
  useOverlayState,
} from "@heroui/react";
import { Eye, GitBranch, History, Pencil, Trash2, Upload } from "lucide-react";
import { useState, type ReactNode } from "react";

import { FormError } from "@/shared/ui/FormError";
import { initial } from "@/shared/ui/initial";

import { VERSIONS_PAGE_SIZE } from "../api";
import {
  useCreatePreview,
  useCreateVersion,
  useDeleteVersion,
  usePageVersions,
  usePublishPage,
} from "../hooks";
import {
  pageErrorMessage,
  pageNumbers,
  previewURL,
  type PageStatus,
  type PageVersion,
} from "../model";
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
  const [page, setPage] = useState(1);
  const { data, error, isPending } = usePageVersions(siteID, pageID, page);
  const publish = usePublishPage(siteID, pageID);
  const fork = useCreateVersion(siteID, pageID);
  const remove = useDeleteVersion(siteID, pageID);
  const preview = useCreatePreview(siteID, pageID);
  const [actionError, setActionError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<PageVersion | null>(null);
  const deleteState = useOverlayState();

  const versions = data?.items ?? [];
  const total = data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / VERSIONS_PAGE_SIZE));
  const first = total === 0 ? 0 : (page - 1) * VERSIONS_PAGE_SIZE + 1;
  const last = Math.min(page * VERSIONS_PAGE_SIZE, total);

  function selectCreated(version: PageVersion) {
    setPage(1);
    onSelect(version);
  }

  function previewVersion(version: PageVersion) {
    setActionError(null);
    const tab = window.open("", "_blank");

    preview.mutate(version.id, {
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
        setActionError(pageErrorMessage(cause, "Could not create a preview link."));
      },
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
        onSuccess: selectCreated,
        onError: (cause) =>
          setActionError(pageErrorMessage(cause, "Could not fork this version.")),
      },
    );
  }

  function rolloutVersion(version: PageVersion) {
    setActionError(null);
    publish.mutate(version.id, {
      onError: (cause) =>
        setActionError(pageErrorMessage(cause, "Could not publish this version.")),
    });
  }

  function askDelete(version: PageVersion) {
    setDeleteTarget(version);
    deleteState.open();
  }

  function confirmDelete() {
    if (!deleteTarget) {
      return;
    }
    const moveToPreviousPage = versions.length === 1 && page > 1;
    setActionError(null);
    remove.mutate(deleteTarget.id, {
      onSuccess: () => {
        deleteState.close();
        setDeleteTarget(null);
        if (moveToPreviousPage) {
          setPage((current) => Math.max(1, current - 1));
        }
      },
      onError: (cause) =>
        setActionError(pageErrorMessage(cause, "Could not delete the version.")),
    });
  }

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <h2 className="flex items-center gap-2 text-lg font-semibold tracking-tight">
            <History aria-hidden className="size-4" />
            Versions
          </h2>
          <p className="text-sm text-muted">
            Every version is editable and shared with the site team. The page
            rolls out one of them; forking copies content into a new version.
          </p>
        </div>
        {canWrite ? (
          <CreateVersionButton pageID={pageID} siteID={siteID} onCreated={selectCreated} />
        ) : null}
      </div>

      {isPending ? (
        <p className="text-sm text-muted" role="status">
          Loading…
        </p>
      ) : null}
      {error ? (
        <FormError>Could not load the versions. Try again.</FormError>
      ) : null}

      {versions.length > 0 ? (
        <Table>
          <Table.ScrollContainer>
            <Table.Content aria-label="Versions" className="min-w-[860px]">
              <Table.Header>
                <Table.Column className="w-[34%] min-w-[240px]" isRowHeader>
                  Version
                </Table.Column>
                <Table.Column className="w-[180px]">Author</Table.Column>
                <Table.Column className="w-[170px]">Status</Table.Column>
                <Table.Column className="w-[160px]">Updated</Table.Column>
                <Table.Column className="w-[200px]">
                  <span className="sr-only">Actions</span>
                </Table.Column>
              </Table.Header>
              <Table.Body>
                {versions.map((version) => {
                  const live = version.id === publishedVersionID;
                  const active = version.id === activeVersionID;
                  const source = version.forked_from_version_id
                    ? versions.find((item) => item.id === version.forked_from_version_id)
                    : undefined;
                  const sourceLabel = source
                    ? `Fork of ${source.name || source.title}`
                    : "Forked version";

                  return (
                    <Table.Row key={version.id}>
                      <Table.Cell>
                        <div className="flex min-w-0 flex-col">
                          <div className="flex min-w-0 items-center gap-1.5">
                            <span className="truncate font-medium text-foreground">
                              {version.name || "Untitled version"}
                            </span>
                            {version.forked_from_version_id ? (
                              <Tooltip delay={0}>
                                <Tooltip.Trigger
                                  aria-label={sourceLabel}
                                  className="inline-flex shrink-0 text-muted"
                                >
                                  <GitBranch aria-hidden className="size-3.5" />
                                </Tooltip.Trigger>
                                <Tooltip.Content>{sourceLabel}</Tooltip.Content>
                              </Tooltip>
                            ) : null}
                          </div>
                          <span className="truncate text-xs text-muted">{version.title}</span>
                        </div>
                      </Table.Cell>
                      <Table.Cell>
                        {version.author ? (
                          <div className="flex min-w-0 items-center gap-2">
                            <span
                              aria-hidden
                              className="flex size-7 shrink-0 items-center justify-center rounded-full bg-default text-xs font-semibold text-foreground"
                            >
                              {initial(version.author.email)}
                            </span>
                            <div className="min-w-0">
                              <div
                                className="truncate text-sm text-muted"
                                title={version.author.email}
                              >
                                {version.author.email}
                              </div>
                              <div className="text-xs text-muted">{version.actor_kind}</div>
                            </div>
                          </div>
                        ) : (
                          <span className="text-sm text-muted">—</span>
                        )}
                      </Table.Cell>
                      <Table.Cell>
                        <div className="flex flex-wrap gap-1">
                          {live ? (
                            <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                              {pageStatus === "hidden" ? "Last live" : "Live"}
                            </span>
                          ) : null}
                          {active ? (
                            <span className="rounded-full bg-accent-soft px-2 py-0.5 text-xs font-medium text-accent-soft-foreground">
                              Editing
                            </span>
                          ) : null}
                          {!live && !active ? (
                            <span className="text-xs text-muted">—</span>
                          ) : null}
                        </div>
                      </Table.Cell>
                      <Table.Cell>
                        <span className="whitespace-nowrap text-sm text-muted">
                          {formatDate(version.updated_at)}
                        </span>
                      </Table.Cell>
                      <Table.Cell>
                        <div className="flex items-center justify-end gap-1">
                          {!active ? (
                            <VersionAction
                              label="Edit this version"
                              onPress={() => onSelect(version)}
                            >
                              <Pencil aria-hidden className="size-4" />
                            </VersionAction>
                          ) : null}
                          <VersionAction
                            isDisabled={preview.isPending}
                            label="Preview"
                            onPress={() => previewVersion(version)}
                          >
                            <Eye aria-hidden className="size-4" />
                          </VersionAction>
                          {canWrite ? (
                            <VersionAction
                              isDisabled={fork.isPending}
                              label="Fork"
                              onPress={() => forkVersion(version)}
                            >
                              <GitBranch aria-hidden className="size-4" />
                            </VersionAction>
                          ) : null}
                          {canPublish && !live ? (
                            <VersionAction
                              isDisabled={publish.isPending}
                              label="Roll out"
                              onPress={() => rolloutVersion(version)}
                            >
                              <Upload aria-hidden className="size-4" />
                            </VersionAction>
                          ) : null}
                          {canPublish && !live ? (
                            <VersionAction
                              danger
                              label="Delete"
                              onPress={() => askDelete(version)}
                            >
                              <Trash2 aria-hidden className="size-4" />
                            </VersionAction>
                          ) : null}
                        </div>
                      </Table.Cell>
                    </Table.Row>
                  );
                })}
              </Table.Body>
            </Table.Content>
          </Table.ScrollContainer>
        </Table>
      ) : null}

      {totalPages > 1 ? (
        <Pagination>
          <Pagination.Summary>
            Showing {first}–{last} of {total} versions
          </Pagination.Summary>
          <Pagination.Content>
            <Pagination.Item>
              <Pagination.Previous
                isDisabled={page === 1}
                onPress={() => setPage((current) => Math.max(1, current - 1))}
              >
                <Pagination.PreviousIcon />
                <span>Previous</span>
              </Pagination.Previous>
            </Pagination.Item>

            {pageNumbers(page, totalPages).map((value, index) =>
              value === "ellipsis" ? (
                <Pagination.Item key={`ellipsis-${index}`}>
                  <Pagination.Ellipsis />
                </Pagination.Item>
              ) : (
                <Pagination.Item key={value}>
                  <Pagination.Link isActive={value === page} onPress={() => setPage(value)}>
                    {value}
                  </Pagination.Link>
                </Pagination.Item>
              ),
            )}

            <Pagination.Item>
              <Pagination.Next
                isDisabled={page === totalPages}
                onPress={() => setPage((current) => Math.min(totalPages, current + 1))}
              >
                <span>Next</span>
                <Pagination.NextIcon />
              </Pagination.Next>
            </Pagination.Item>
          </Pagination.Content>
        </Pagination>
      ) : null}

      <FormError>{actionError}</FormError>
      {!isPending && !error && versions.length === 0 ? (
        <p className="text-sm text-muted">No versions yet. Create one to start editing.</p>
      ) : null}

      <Modal.Backdrop isOpen={deleteState.isOpen} onOpenChange={deleteState.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Delete this version?</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                {deleteTarget?.name ? `“${deleteTarget.name}” and its content` : "The version and its content"}{" "}
                are removed permanently. Preview links to it stop working. The page
                stays on the live version.
              </p>
            </Modal.Header>
            <Modal.Body>
              <div className="flex justify-end gap-2">
                <Button slot="close" variant="secondary">
                  Cancel
                </Button>
                <Button
                  isDisabled={remove.isPending}
                  variant="danger"
                  onPress={confirmDelete}
                >
                  {remove.isPending ? "Deleting…" : "Delete version"}
                </Button>
              </div>
            </Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </div>
  );
}

function VersionAction({
  label,
  danger = false,
  isDisabled = false,
  onPress,
  children,
}: {
  label: string;
  danger?: boolean;
  isDisabled?: boolean;
  onPress: () => void;
  children: ReactNode;
}) {
  return (
    <Tooltip delay={0}>
      <Button
        isIconOnly
        aria-label={label}
        className={danger ? "text-danger" : undefined}
        isDisabled={isDisabled}
        size="sm"
        variant="ghost"
        onPress={onPress}
      >
        {children}
      </Button>
      <Tooltip.Content>{label}</Tooltip.Content>
    </Tooltip>
  );
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short",
});

function formatDate(value: string): string {
  return dateFormat.format(new Date(value));
}
