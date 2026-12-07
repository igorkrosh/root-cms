"use client";

import {
  Button,
  Card,
  Input,
  Label,
  Tabs,
  TextArea,
  TextField,
} from "@heroui/react";
import { ExternalLink, Eye, EyeOff, Save, Upload } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";

import { useSession } from "@/features/auth";
import {
  BlockList,
  useComponents,
} from "@/features/content";
import {
  CreateVersionButton,
  DeletePageButton,
  PERMISSION_CONTENT_PUBLISH,
  PERMISSION_CONTENT_WRITE,
  VersionList,
  pageErrorMessage,
  previewURL,
  useCreatePreview,
  useCreateVersion,
  useHidePage,
  usePage,
  usePageVersions,
  usePublishPage,
  useUpdatePagePath,
  useVersion,
  useVersionEditor,
  type PageDetail,
  type SaveStatus,
  type PageStatus,
  type PageVersion,
} from "@/features/page";
import { useSite } from "@/features/site";
import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

export default function PageEditor({
  siteID,
  pageID,
}: {
  siteID: string;
  pageID: string;
}) {
  const { data, error, isPending } = usePage(siteID, pageID);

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
          <Card.Title>Page unavailable</Card.Title>
          <Card.Description>{pageError(error)}</Card.Description>
        </Card.Header>
      </Card>
    );
  }

  return <PageEditorVersions detail={data} pageID={pageID} siteID={siteID} />;
}

function PageEditorVersions({
  siteID,
  pageID,
  detail,
}: {
  siteID: string;
  pageID: string;
  detail: PageDetail;
}) {
  const router = useRouter();
  const searchParams = useSearchParams();
  const firstPage = usePageVersions(siteID, pageID, 1);

  const requested = searchParams.get("version");
  const defaultVersion = firstPage.data?.items[0];
  const versionID = requested ?? defaultVersion?.id ?? null;
  const versionQuery = useVersion(siteID, pageID, versionID);
  const selected = versionQuery.data ?? (requested === null ? defaultVersion : undefined);

  useEffect(() => {
    if (selected && requested !== selected.id) {
      router.replace(`/sites/${siteID}/pages/${pageID}?version=${selected.id}`, {
        scroll: false,
      });
    }
  }, [selected, requested, router, siteID, pageID]);

  if (firstPage.isPending || (versionID !== null && !selected && versionQuery.isPending)) {
    return (
      <p className="text-sm text-muted" role="status">
        Loading versions…
      </p>
    );
  }

  if (firstPage.error) {
    return (
      <Card className="mx-auto w-full max-w-3xl">
        <Card.Header>
          <Card.Title>Versions unavailable</Card.Title>
          <Card.Description>Could not load the versions. Try again.</Card.Description>
        </Card.Header>
      </Card>
    );
  }

  if (!versionID) {
    return (
      <Card className="mx-auto w-full max-w-3xl">
        <Card.Header>
          <Card.Title>No versions yet</Card.Title>
          <Card.Description>
            This page has no content. Create a version to start editing.
          </Card.Description>
        </Card.Header>
        <Card.Content>
          <CreateVersionButton
            pageID={pageID}
            siteID={siteID}
            onCreated={(version) => selectVersion(router, siteID, pageID, version.id)}
          />
        </Card.Content>
      </Card>
    );
  }

  if (!selected) {
    return (
      <Card className="mx-auto w-full max-w-3xl">
        <Card.Header>
          <Card.Title>Version unavailable</Card.Title>
          <Card.Description>
            This version does not exist or was deleted.
          </Card.Description>
        </Card.Header>
        {defaultVersion ? (
          <Card.Content>
            <Button
              variant="secondary"
              onPress={() => selectVersion(router, siteID, pageID, defaultVersion.id)}
            >
              Open latest version
            </Button>
          </Card.Content>
        ) : null}
      </Card>
    );
  }

  return (
    <VersionEditor
      key={selected.id}
      detail={detail}
      pageID={pageID}
      siteID={siteID}
      version={selected}
      onSelect={(version) => selectVersion(router, siteID, pageID, version.id)}
      onRefreshVersion={async () => {
        const result = await versionQuery.refetch();
        return result.data;
      }}
    />
  );
}

function VersionEditor({
  siteID,
  pageID,
  detail,
  version,
  onSelect,
  onRefreshVersion,
}: {
  siteID: string;
  pageID: string;
  detail: PageDetail;
  version: PageVersion;
  onSelect: (version: PageVersion) => void;
  onRefreshVersion: () => Promise<PageVersion | undefined>;
}) {
  const router = useRouter();
  const { data: session } = useSession();
  const { data: site } = useSite(siteID);
  const { data: componentsData } = useComponents();

  const canWrite = session?.permissions.includes(PERMISSION_CONTENT_WRITE) ?? false;
  const canPublish = session?.permissions.includes(PERMISSION_CONTENT_PUBLISH) ?? false;

  const {
    editor,
    setEditor,
    revision,
    status,
    conflict,
    error: saveError,
    save,
    reload,
    isSaving,
    isDirty,
  } = useVersionEditor({
    siteID,
    pageID,
    version,
    enabled: canWrite,
  });

  const publish = usePublishPage(siteID, pageID);
  const hide = useHidePage(siteID, pageID);
  const preview = useCreatePreview(siteID, pageID);
  const fork = useCreateVersion(siteID, pageID);
  const rename = useUpdatePagePath(siteID, pageID);

  const [path, setPathState] = useState<string | null>(null);
  const [publishError, setPublishError] = useState<string | null>(null);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [pathError, setPathError] = useState<string | null>(null);

  const currentPath = path ?? detail.page.path;
  const busy = isSaving || isDirty;
  const publicURL =
    detail.page.status === "published" && site
      ? `https://${site.host}${detail.page.path}`
      : null;
  const isPointer = detail.page.published_version_id === version.id;
  const isLive = detail.page.status === "published" && isPointer;
  const templateCurrentVersionID = detail.page.template_current_version_id;
  const templateBehind =
    detail.page.template_id != null &&
    version.template_version_id != null &&
    templateCurrentVersionID != null &&
    templateCurrentVersionID !== version.template_version_id;

  function handleSelect(next: PageVersion) {
    if (
      isDirty &&
      !window.confirm("You have unsaved changes. Open another version and lose them?")
    ) {
      return;
    }
    onSelect(next);
  }

  // shortcut: only link clicks are guarded; programmatic navigation (the site
  // switcher, sign-out) is not.
  useEffect(() => {
    if (!isDirty) {
      return;
    }

    function onDocumentClick(event: MouseEvent) {
      if (
        event.defaultPrevented ||
        event.button !== 0 ||
        event.metaKey ||
        event.ctrlKey ||
        event.shiftKey ||
        event.altKey
      ) {
        return;
      }

      const target = event.target;
      const anchor = target instanceof Element ? target.closest("a[href]") : null;
      if (
        !(anchor instanceof HTMLAnchorElement) ||
        anchor.target === "_blank" ||
        anchor.origin !== window.location.origin
      ) {
        return;
      }

      if (!window.confirm("You have unsaved changes. Leave this page and lose them?")) {
        event.preventDefault();
        event.stopPropagation();
      }
    }

    document.addEventListener("click", onDocumentClick, true);
    return () => document.removeEventListener("click", onDocumentClick, true);
  }, [isDirty]);

  function handlePublish() {
    setPublishError(null);
    publish.mutate(version.id, {
      onError: (cause) =>
        setPublishError(pageErrorMessage(cause, "Could not publish. Try again.")),
    });
  }

  function handleHide() {
    setPublishError(null);
    hide.mutate(undefined, {
      onError: (cause) =>
        setPublishError(pageErrorMessage(cause, "Could not hide the page.")),
    });
  }

  function handleShow() {
    setPublishError(null);
    if (!detail.page.published_version_id) {
      return;
    }
    publish.mutate(detail.page.published_version_id, {
      onError: (cause) =>
        setPublishError(pageErrorMessage(cause, "Could not show the page.")),
    });
  }

  function handlePreview() {
    setPreviewError(null);
    const tab = window.open("", "_blank");

    preview.mutate(version.id, {
      onSuccess: (link) => {
        const url = previewURL(link, site?.host, window.location.port);
        if (tab) {
          tab.opener = null;
          tab.location.href = url;
          return;
        }
        window.open(url, "_blank", "noopener,noreferrer");
      },
      onError: (cause) => {
        tab?.close();
        setPreviewError(
          pageErrorMessage(cause, "Could not create a preview link. Try again."),
        );
      },
    });
  }

  async function reloadVersion() {
    const fresh = await onRefreshVersion();
    if (fresh) {
      reload(fresh);
    }
  }

  function saveCopyAsVersion() {
    if (editor.title.trim() === "") {
      return;
    }
    setActionError(null);
    fork.mutate(
      {
        title: editor.title,
        seo: editor.seo,
        blocks: editor.blocks,
        name: editor.name || "Saved from conflict",
      },
      {
        onSuccess: (created) => onSelect(created),
        onError: (cause) =>
          setActionError(
            pageErrorMessage(cause, "Could not save your copy. Try again."),
          ),
      },
    );
  }

  function handleRename(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPathError(null);

    rename.mutate(
      { path: currentPath },
      {
        onSuccess: (page) => setPathState(page.path),
        onError: (cause) =>
          setPathError(
            cause instanceof ApiError && cause.code === "path_taken"
              ? "A page with this path already exists."
              : pageErrorMessage(cause, "Could not change the path. Try again."),
          ),
      },
    );
  }

  return (
    <div className="flex w-full flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0 space-y-1">
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="truncate text-2xl font-semibold tracking-tight">
              {editor.title || detail.page.title || "Untitled page"}
            </h1>
            <PageStatusBadge status={detail.page.status} />
            <span className="text-xs text-muted">{saveStatus(status)}</span>
          </div>
          <div className="flex flex-wrap items-center gap-2 text-sm text-muted">
            <span>
              Editing{" "}
              <span className="text-foreground">
                {editor.name || "Untitled version"}
              </span>
            </span>
            {isLive ? (
              <span className="rounded-full bg-warning-soft px-2 py-0.5 text-xs font-medium text-warning-soft-foreground">
                Live version
              </span>
            ) : null}
            <span>· {detail.page.path}</span>
            {detail.page.template_id ? (
              <span>
                · fixed by{" "}
                <Link
                  className="text-foreground hover:underline"
                  href={`/sites/${siteID}/templates/${detail.page.template_id}?tab=versions`}
                >
                  {detail.page.template_name || "template"}
                </Link>
                {version.template_version_id ? (
                  <span className="text-muted">
                    {" "}
                    · version {version.template_version_id.slice(0, 8)}…
                    {detail.page.template_current_version_id ===
                    version.template_version_id
                      ? " (current)"
                      : " (older than current)"}
                  </span>
                ) : null}
              </span>
            ) : null}
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {publicURL ? (
            <Link
              className="inline-flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted transition-colors hover:bg-surface-secondary hover:text-foreground"
              href={publicURL}
              rel="noreferrer"
              target="_blank"
            >
              <ExternalLink aria-hidden className="size-4" />
              Open page
            </Link>
          ) : null}
          <Button
            isDisabled={preview.isPending || busy}
            variant="secondary"
            onPress={handlePreview}
          >
            <Eye aria-hidden className="size-4" />
            {preview.isPending ? "Preparing…" : "Preview"}
          </Button>
          {canWrite ? (
            <CreateVersionButton
              fromVersion={version}
              isDisabled={busy}
              pageID={pageID}
              siteID={siteID}
              onCreated={onSelect}
            />
          ) : null}
          {canPublish && !isLive && !(detail.page.status === "hidden" && isPointer) ? (
            <Button
              isDisabled={publish.isPending || busy}
              variant="secondary"
              onPress={handlePublish}
            >
              <Upload aria-hidden className="size-4" />
              {publish.isPending ? "Publishing…" : "Roll out this version"}
            </Button>
          ) : null}
          {canWrite ? (
            <Button
              isDisabled={
                isSaving ||
                !isDirty ||
                conflict ||
                editor.title.trim() === ""
              }
              onPress={save}
            >
              <Save aria-hidden className="size-4" />
              {isSaving ? "Saving…" : "Save"}
            </Button>
          ) : null}
        </div>
      </div>

      {isLive ? (
        <Card className="border border-warning/40 bg-warning/5">
          <Card.Header>
            <Card.Title>This version is live</Card.Title>
            <Card.Description>
              Saving changes updates the public page immediately. Fork it first if
              you want to prepare changes without touching the live site.
            </Card.Description>
          </Card.Header>
        </Card>
      ) : null}

      {templateBehind ? (
        <Card className="border border-warning/40 bg-warning/5">
          <Card.Header>
            <Card.Title>Template version is behind</Card.Title>
            <Card.Description>
              This version is pinned to template version{" "}
              {version.template_version_id?.slice(0, 8)}…; the template now has{" "}
              {templateCurrentVersionID?.slice(0, 8)}…. A roll-out applies to
              every page bound to the template.
            </Card.Description>
          </Card.Header>
          <Card.Content>
            <Link
              className="inline-flex items-center gap-2 rounded-lg bg-surface-secondary px-3 py-2 text-sm font-medium text-foreground transition-colors hover:bg-surface-tertiary"
              href={`/sites/${siteID}/templates/${detail.page.template_id}?tab=versions`}
            >
              Open template versions
            </Link>
          </Card.Content>
        </Card>
      ) : null}

      {conflict ? (
        <Card className="border border-warning/40 bg-warning/5">
          <Card.Header>
            <Card.Title>Version changed in another tab</Card.Title>
            <Card.Description>
              Your local changes are still here. Reload the server version, or keep
              your text as a separate version and continue there.
            </Card.Description>
          </Card.Header>
          <Card.Content className="flex flex-wrap gap-2">
            <Button variant="secondary" onPress={() => void reloadVersion()}>
              Reload
            </Button>
            <Button
              isDisabled={fork.isPending || editor.title.trim() === ""}
              onPress={saveCopyAsVersion}
            >
              {fork.isPending ? "Saving…" : "Save my copy as a new version"}
            </Button>
          </Card.Content>
        </Card>
      ) : null}

      <FormError>{saveError}</FormError>
      <FormError>{publishError}</FormError>
      <FormError>{previewError}</FormError>
      <FormError>{actionError}</FormError>

      <Tabs defaultSelectedKey="general">
        <Tabs.ListContainer className="self-start">
          <Tabs.List aria-label="Page editor">
            <Tabs.Tab id="general">
              General
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="content">
              Content
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="versions">
              Versions
              <Tabs.Indicator />
            </Tabs.Tab>
          </Tabs.List>
        </Tabs.ListContainer>

        <Tabs.Panel className="pt-4" id="general">
          <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
            <div className="flex min-w-0 flex-col gap-6">
              <Card>
                <Card.Header>
                  <Card.Title>Version</Card.Title>
                  <Card.Description>
                    The title and content belong to this version. The path belongs
                    to the page.
                  </Card.Description>
                </Card.Header>
                <Card.Content className="flex flex-col gap-4">
                  <TextField
                    isDisabled={!canWrite}
                    isRequired
                    value={editor.name}
                    variant="secondary"
                    onChange={(name) => setEditor({ ...editor, name })}
                  >
                    <Label>Version name</Label>
                    <Input placeholder="Before the redesign" />
                  </TextField>

                  <TextField
                    isDisabled={!canWrite}
                    isRequired
                    value={editor.title}
                    variant="secondary"
                    onChange={(title) => setEditor({ ...editor, title })}
                  >
                    <Label>Title</Label>
                    <Input placeholder="About us" />
                  </TextField>

                  <form className="flex flex-col gap-2" onSubmit={handleRename}>
                    <TextField
                      isDisabled={!canWrite}
                      isRequired
                      value={currentPath}
                      variant="secondary"
                      onChange={setPathState}
                    >
                      <Label>Path</Label>
                      <Input placeholder="/about" />
                    </TextField>
                    {canWrite && currentPath !== detail.page.path ? (
                      <div className="flex items-center gap-2">
                        <Button
                          isDisabled={rename.isPending || currentPath.trim() === ""}
                          size="sm"
                          type="submit"
                          variant="secondary"
                        >
                          {rename.isPending ? "Renaming…" : "Change path"}
                        </Button>
                        <Button
                          size="sm"
                          type="button"
                          variant="ghost"
                          onPress={() => {
                            setPathState(detail.page.path);
                            setPathError(null);
                          }}
                        >
                          Reset
                        </Button>
                      </div>
                    ) : null}
                    <FormError>{pathError}</FormError>
                  </form>
                </Card.Content>
              </Card>

              <Card>
                <Card.Header>
                  <Card.Title>SEO</Card.Title>
                  <Card.Description>
                    The rolled-out version defines the head of the public page.
                  </Card.Description>
                </Card.Header>
                <Card.Content className="flex flex-col gap-4">
                  <TextField
                    isDisabled={!canWrite}
                    value={editor.seo.title}
                    variant="secondary"
                    onChange={(title) =>
                      setEditor({
                        ...editor,
                        seo: { ...editor.seo, title },
                      })
                    }
                  >
                    <Label>Title override</Label>
                    <Input placeholder="About us" />
                  </TextField>
                  <TextField
                    isDisabled={!canWrite}
                    value={editor.seo.description}
                    variant="secondary"
                    onChange={(description) =>
                      setEditor({
                        ...editor,
                        seo: { ...editor.seo, description },
                      })
                    }
                  >
                    <Label>Meta description</Label>
                    <TextArea rows={3} />
                  </TextField>
                </Card.Content>
              </Card>
            </div>

            <div className="flex min-w-0 flex-col gap-6">
              <Card>
                <Card.Header>
                  <Card.Title>Page status</Card.Title>
                  <Card.Description>
                    {pageStatusDescription(detail.page.status)}
                  </Card.Description>
                </Card.Header>
                <Card.Content className="flex flex-col gap-3 text-sm text-muted">
                  <p>
                    Live version:{" "}
                    <span className="text-foreground">
                      {detail.published_version?.name ??
                        detail.published_version?.title ??
                        "none"}
                    </span>
                  </p>
                  {!canWrite && !canPublish ? (
                    <p>You can read this page but not change it.</p>
                  ) : null}
                  {canPublish && detail.page.status === "published" ? (
                    <Button
                      isDisabled={hide.isPending}
                      size="sm"
                      variant="secondary"
                      onPress={handleHide}
                    >
                      <EyeOff aria-hidden className="size-4" />
                      {hide.isPending ? "Hiding…" : "Hide page"}
                    </Button>
                  ) : null}
                  {canPublish &&
                  detail.page.status === "hidden" &&
                  detail.page.published_version_id ? (
                    <Button
                      isDisabled={publish.isPending}
                      size="sm"
                      variant="secondary"
                      onPress={handleShow}
                    >
                      <Eye aria-hidden className="size-4" />
                      {publish.isPending ? "Showing…" : "Show page"}
                    </Button>
                  ) : null}
                </Card.Content>
              </Card>

              {canWrite ? (
                <Card className="border border-danger/40 bg-danger/5">
                  <Card.Header>
                    <Card.Title className="text-danger">Danger zone</Card.Title>
                    <Card.Description>
                      Deleting the page removes every version and the public URL.
                    </Card.Description>
                  </Card.Header>
                  <Card.Content>
                    <DeletePageButton
                      page={detail.page}
                      siteID={siteID}
                      onDeleted={() => router.push(`/sites/${siteID}/pages`)}
                    />
                  </Card.Content>
                </Card>
              ) : null}
            </div>
          </div>
        </Tabs.Panel>

        <Tabs.Panel className="pt-4" id="content">
          <BlockList
            blocks={editor.blocks}
            components={componentsData?.items ?? []}
            formKey={revision}
            isDisabled={!canWrite}
            isStructureLocked={version.template_version_id != null}
            templateName={detail.page.template_name ?? undefined}
            onChange={(blocks) => setEditor({ ...editor, blocks })}
          />
        </Tabs.Panel>

        <Tabs.Panel className="flex flex-col gap-6 pt-4" id="versions">
          <VersionList
            activeVersionID={version.id}
            canPublish={canPublish}
            canWrite={canWrite}
            pageID={pageID}
            pageStatus={detail.page.status}
            publicHost={site?.host}
            publishedVersionID={detail.page.published_version_id}
            siteID={siteID}
            onSelect={handleSelect}
          />
        </Tabs.Panel>
      </Tabs>
    </div>
  );
}

function PageStatusBadge({ status }: { status: PageStatus }) {
  switch (status) {
    case "published":
      return (
        <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
          Published
        </span>
      );
    case "hidden":
      return (
        <span className="rounded-full bg-warning-soft px-2 py-0.5 text-xs font-medium text-warning-soft-foreground">
          Hidden
        </span>
      );
    default:
      return (
        <span className="rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted">
          Draft
        </span>
      );
  }
}

function pageStatusDescription(status: PageStatus): string {
  switch (status) {
    case "published":
      return "The page is live and rolls out one version at its public path.";
    case "hidden":
      return "The page answers 404 publicly. The last live version is kept, so showing it again is instant.";
    default:
      return "The page has never been published. Nothing is public yet.";
  }
}

function selectVersion(
  router: ReturnType<typeof useRouter>,
  siteID: string,
  pageID: string,
  versionID: string,
) {
  router.replace(`/sites/${siteID}/pages/${pageID}?version=${versionID}`, {
    scroll: false,
  });
}

function saveStatus(status: SaveStatus): string {
  switch (status) {
    case "saving":
      return "Saving…";
    case "dirty":
      return "Unsaved changes";
    case "conflict":
      return "Conflict";
    default:
      return "Saved";
  }
}

function pageError(error: unknown): string {
  if (error instanceof ApiError && error.status === 404) {
    return "The page does not exist or you are not a member of the site.";
  }
  if (error instanceof ApiError) {
    return error.message;
  }

  return "Could not load the page. Try again.";
}
