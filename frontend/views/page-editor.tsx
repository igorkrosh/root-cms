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
import { ExternalLink, Eye, Save, Upload } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";

import { useSession } from "@/features/auth";
import { BlockList, useComponents } from "@/features/content";
import {
  CreateVersionButton,
  DeletePageButton,
  PERMISSION_CONTENT_PUBLISH,
  PERMISSION_CONTENT_WRITE,
  VersionList,
  editorStateFromDraft,
  editorStateFromVersion,
  pageErrorMessage,
  previewURL,
  useCreatePreview,
  useDeleteDraft,
  useDraftAutosave,
  usePage,
  usePublishPage,
  useResolveDraftConflict,
  useStartDraftFromVersion,
  useUpdatePagePath,
  type EditorState,
  type PageDetail,
  type PageVersion,
} from "@/features/page";
import { useSite } from "@/features/site";
import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

const EMPTY: EditorState = {
  title: "",
  seo: { title: "", description: "" },
  blocks: [],
};

export default function PageEditor({
  siteID,
  pageID,
}: {
  siteID: string;
  pageID: string;
}) {
  const { data, error, isPending, refetch } = usePage(siteID, pageID);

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

  return (
    <PageEditorForm
      detail={data}
      pageID={pageID}
      siteID={siteID}
      onReload={async () => {
        const result = await refetch();
        return result.data;
      }}
    />
  );
}

function PageEditorForm({
  siteID,
  pageID,
  detail,
  onReload,
}: {
  siteID: string;
  pageID: string;
  detail: PageDetail;
  onReload: () => Promise<PageDetail | undefined>;
}) {
  const router = useRouter();
  const { data: session } = useSession();
  const { data: site } = useSite(siteID);
  const { data: componentsData } = useComponents();

  const canWrite = session?.permissions.includes(PERMISSION_CONTENT_WRITE) ?? false;
  const canPublish = session?.permissions.includes(PERMISSION_CONTENT_PUBLISH) ?? false;

  const initial = initialEditor(detail);
  const initialVersion = detail.draft?.version ?? 0;
  const autosave = useDraftAutosave({
    siteID,
    pageID,
    initial,
    initialVersion,
    enabled: canWrite,
  });

  const publish = usePublishPage(siteID, pageID);
  const preview = useCreatePreview(siteID, pageID);
  const resolve = useResolveDraftConflict(siteID, pageID);
  const start = useStartDraftFromVersion(siteID, pageID);
  const discard = useDeleteDraft(siteID, pageID);
  const rename = useUpdatePagePath(siteID, pageID);

  const [path, setPathState] = useState<string | null>(null);
  const [publishError, setPublishError] = useState<string | null>(null);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [pathError, setPathError] = useState<string | null>(null);

  const currentPath = path ?? detail.page.path;
  const busy = autosave.isSaving || autosave.isDirty;
  const publicURL = site ? `https://${site.host}${detail.page.path}` : null;

  function handleSave() {
    autosave.saveNow();
  }

  function handlePublish() {
    setPublishError(null);
    publish.mutate(undefined, {
      onError: (cause) =>
        setPublishError(pageErrorMessage(cause, "Could not publish. Try again.")),
    });
  }

  function handlePreview() {
    setPreviewError(null);
    const tab = window.open("", "_blank");

    preview.mutate(undefined, {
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

  async function reloadDraft() {
    const refreshed = await onReload();
    if (!refreshed) {
      return;
    }
    autosave.reload(initialEditor(refreshed), refreshed.draft?.version ?? 0);
  }

  function keepMine() {
    setActionError(null);
    resolve.mutate(
      {
        title: autosave.editor.title,
        seo: autosave.editor.seo,
        blocks: autosave.editor.blocks,
        message: "Saved from conflict",
      },
      {
        onSuccess: (resolution) => autosave.replaceWithDraft(resolution.draft),
        onError: (cause) =>
          setActionError(
            pageErrorMessage(cause, "Could not save your version. Try again."),
          ),
      },
    );
  }

  function startFromVersion(version: PageVersion) {
    if (
      autosave.isDirty &&
      !window.confirm("Replace your current draft with this version?")
    ) {
      return;
    }

    setActionError(null);
    start.mutate(
      { version_id: version.id, draft_version: autosave.version },
      {
        onSuccess: (draft) => autosave.replaceWithDraft(draft),
        onError: (cause) =>
          setActionError(
            pageErrorMessage(cause, "Could not start from this version."),
          ),
      },
    );
  }

  function discardDraft() {
    if (!window.confirm("Discard your draft? This cannot be undone.")) {
      return;
    }

    setActionError(null);
    discard.mutate(undefined, {
      onSuccess: () => void reloadDraft(),
      onError: (cause) =>
        setActionError(pageErrorMessage(cause, "Could not discard the draft.")),
    });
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
              {autosave.editor.title || detail.page.title || "Untitled page"}
            </h1>
            <span
              className={
                detail.page.published
                  ? "rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground"
                  : "rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted"
              }
            >
              {detail.page.published ? "Published" : "Draft"}
            </span>
            <span className="text-xs text-muted">{autosaveStatus(autosave.status)}</span>
          </div>
          <p className="text-sm text-muted">{detail.page.path}</p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {publicURL && detail.page.published ? (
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
          {canWrite && detail.draft ? (
            <Button
              isDisabled={preview.isPending || busy}
              variant="secondary"
              onPress={handlePreview}
            >
              <Eye aria-hidden className="size-4" />
              {preview.isPending ? "Preparing…" : "Preview"}
            </Button>
          ) : null}
          {canWrite ? (
            <CreateVersionButton
              isDisabled={busy || !detail.draft}
              pageID={pageID}
              siteID={siteID}
            />
          ) : null}
          {canPublish ? (
            <Button
              isDisabled={publish.isPending || busy || !detail.draft}
              variant="secondary"
              onPress={handlePublish}
            >
              <Upload aria-hidden className="size-4" />
              {publish.isPending ? "Publishing…" : "Publish"}
            </Button>
          ) : null}
          {canWrite ? (
            <Button
              isDisabled={
                autosave.isSaving ||
                !autosave.isDirty ||
                autosave.conflict ||
                autosave.editor.title.trim() === ""
              }
              onPress={handleSave}
            >
              <Save aria-hidden className="size-4" />
              Save
            </Button>
          ) : null}
        </div>
      </div>

      {autosave.conflict ? (
        <Card className="border border-warning/40 bg-warning/5">
          <Card.Header>
            <Card.Title>Draft changed in another tab</Card.Title>
            <Card.Description>
              Your local changes are still here. Reload the other draft, or keep
              your text as a version and continue in your draft.
            </Card.Description>
          </Card.Header>
          <Card.Content className="flex flex-wrap gap-2">
            <Button variant="secondary" onPress={() => void reloadDraft()}>
              Reload
            </Button>
            <Button isDisabled={resolve.isPending} onPress={keepMine}>
              {resolve.isPending ? "Saving…" : "Save my version and continue"}
            </Button>
          </Card.Content>
        </Card>
      ) : null}

      <FormError>{autosave.error}</FormError>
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

        <Tabs.Panel className="flex flex-col gap-6 pt-4" id="general">
          <Card>
            <Card.Header>
              <Card.Title>Page</Card.Title>
              <Card.Description>
                Your draft is personal. Saves and autosave never touch another
                user&apos;s draft.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-4">
              <TextField
                isDisabled={!canWrite}
                isRequired
                value={autosave.editor.title}
                variant="secondary"
                onChange={(title) => autosave.setEditor({ ...autosave.editor, title })}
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
                The published version defines the head of the public page.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-4">
              <TextField
                isDisabled={!canWrite}
                value={autosave.editor.seo.title}
                variant="secondary"
                onChange={(title) =>
                  autosave.setEditor({
                    ...autosave.editor,
                    seo: { ...autosave.editor.seo, title },
                  })
                }
              >
                <Label>Title override</Label>
                <Input placeholder="About us" />
              </TextField>
              <TextField
                isDisabled={!canWrite}
                value={autosave.editor.seo.description}
                variant="secondary"
                onChange={(description) =>
                  autosave.setEditor({
                    ...autosave.editor,
                    seo: { ...autosave.editor.seo, description },
                  })
                }
              >
                <Label>Meta description</Label>
                <TextArea rows={3} />
              </TextField>
            </Card.Content>
          </Card>

          <Card>
            <Card.Header>
              <Card.Title>Draft</Card.Title>
              <Card.Description>
                Autosave keeps your working copy current. Versions are created
                only explicitly or by publishing.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-3 text-sm text-muted">
              <p>
                {detail.page.published
                  ? "This page is public through its published version."
                  : "This page has never been published."}
              </p>
              {!canWrite && !canPublish ? (
                <p>You can read this page but not change it.</p>
              ) : null}
              {canWrite ? (
                <Button
                  isDisabled={discard.isPending}
                  size="sm"
                  variant="ghost"
                  onPress={discardDraft}
                >
                  Discard my draft
                </Button>
              ) : null}
            </Card.Content>
          </Card>

          {canWrite ? (
            <Card className="border border-danger/40 bg-danger/5">
              <Card.Header>
                <Card.Title className="text-danger">Danger zone</Card.Title>
                <Card.Description>
                  Deleting the page removes its drafts, versions and the public
                  URL.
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
        </Tabs.Panel>

        <Tabs.Panel className="flex flex-col gap-6 pt-4" id="content">
          <Card>
            <Card.Header>
              <Card.Title>Blocks</Card.Title>
              <Card.Description>
                The draft is this ordered list. Forms are generated from each
                component&apos;s schema.
              </Card.Description>
            </Card.Header>
            <Card.Content>
              <BlockList
                blocks={autosave.editor.blocks}
                components={componentsData?.items ?? []}
                formKey={autosave.version}
                isDisabled={!canWrite}
                onChange={(blocks) => autosave.setEditor({ ...autosave.editor, blocks })}
              />
            </Card.Content>
          </Card>
        </Tabs.Panel>

        <Tabs.Panel className="flex flex-col gap-6 pt-4" id="versions">
          <VersionList
            canPublish={canPublish}
            canWrite={canWrite}
            pageID={pageID}
            publicHost={site?.host}
            publishedVersionID={detail.page.published_version_id}
            siteID={siteID}
            onStart={startFromVersion}
          />
        </Tabs.Panel>
      </Tabs>
    </div>
  );
}

function initialEditor(detail: PageDetail): EditorState {
  if (detail.draft) {
    return editorStateFromDraft(detail.draft);
  }
  if (detail.published_version) {
    return editorStateFromVersion(detail.published_version);
  }
  return EMPTY;
}

function autosaveStatus(status: string): string {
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
