"use client";

import { Button, Card, Input, Label, TextArea, TextField } from "@heroui/react";
import { ExternalLink, Eye, Save, Upload } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";

import { useSession } from "@/features/auth";
import { BlockList, useComponents } from "@/features/content";
import {
  DeletePageButton,
  PERMISSION_CONTENT_PUBLISH,
  PERMISSION_CONTENT_WRITE,
  RevisionList,
  editorStateFromRevision,
  pageErrorMessage,
  previewURL,
  sameContent,
  useCreatePreview,
  usePage,
  usePublishPage,
  useSaveRevision,
  useUpdatePagePath,
  type EditorState,
  type PageRevision,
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
  const router = useRouter();
  const { data: session } = useSession();
  const { data: site } = useSite(siteID);
  const { data: componentsData } = useComponents();
  const { data, error, isPending } = usePage(siteID, pageID);

  const save = useSaveRevision(siteID, pageID);
  const publish = usePublishPage(siteID, pageID);
  const preview = useCreatePreview(siteID, pageID);
  const rename = useUpdatePagePath(siteID, pageID);

  const [editorState, setEditorState] = useState<EditorState | null>(null);
  const [baselineState, setBaselineState] = useState<EditorState | null>(null);
  const [pathState, setPathState] = useState<string | null>(null);
  const [formKey, setFormKey] = useState(0);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [publishError, setPublishError] = useState<string | null>(null);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [pathError, setPathError] = useState<string | null>(null);

  const canWrite = session?.permissions.includes(PERMISSION_CONTENT_WRITE) ?? false;
  const canPublish = session?.permissions.includes(PERMISSION_CONTENT_PUBLISH) ?? false;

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

  // The first render uses the fetched draft; afterwards the local state, so a
  // refetch after saving never overwrites unsaved edits.
  const initialEditor = editorStateFromRevision(data.draft);
  const editor = editorState ?? initialEditor;
  const baseline = baselineState ?? initialEditor;
  const path = pathState ?? data.page.path;

  const isDirty = !sameContent(editor, baseline);
  const canSave = canWrite && editor.title.trim() !== "" && !save.isPending;
  const publicURL = site ? `https://${site.host}${data.page.path}` : null;

  function update(next: Partial<EditorState>) {
    setEditorState((current) => ({ ...(current ?? initialEditor), ...next }));
  }

  function handleSave() {
    setSaveError(null);

    save.mutate(
      {
        title: editor.title,
        seo: editor.seo,
        blocks: editor.blocks,
        message: editor.message,
      },
      {
        onSuccess: (revision) => {
          const next = editorStateFromRevision(revision);
          setEditorState(next);
          setBaselineState(next);
          setFormKey((value) => value + 1);
        },
        onError: (cause) => setSaveError(saveErrorMessage(cause)),
      },
    );
  }

  function handlePublish() {
    setPublishError(null);

    publish.mutate(undefined, {
      onError: (cause) => setPublishError(pageErrorMessage(cause, "Could not publish. Try again.")),
    });
  }

  function handlePreview(revisionID?: string) {
    setPreviewError(null);

    // Opening the tab synchronously keeps the popup blocker out of the way;
    // the signed URL arrives after the request.
    const tab = window.open("", "_blank");

    preview.mutate(revisionID, {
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

  function handleRename(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPathError(null);

    rename.mutate(
      { path },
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

  function loadRevision(revision: PageRevision) {
    setEditorState(editorStateFromRevision(revision));
    setFormKey((value) => value + 1);
  }

  return (
    <div className="flex w-full flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0 space-y-1">
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="truncate text-2xl font-semibold tracking-tight">
              {data.page.title}
            </h1>
            <span
              className={
                data.page.published
                  ? "rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground"
                  : "rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted"
              }
            >
              {data.page.published ? "Published" : "Draft"}
            </span>
          </div>
          <p className="text-sm text-muted">{data.page.path}</p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {publicURL && data.page.published ? (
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
            isDisabled={preview.isPending || isDirty || save.isPending}
            variant="secondary"
            onPress={() => handlePreview()}
          >
            <Eye aria-hidden className="size-4" />
            {preview.isPending ? "Preparing…" : "Preview"}
          </Button>
          {canPublish ? (
            <Button
              isDisabled={publish.isPending || isDirty || save.isPending}
              variant="secondary"
              onPress={handlePublish}
            >
              <Upload aria-hidden className="size-4" />
              {publish.isPending ? "Publishing…" : "Publish"}
            </Button>
          ) : null}
          {canWrite ? (
            <Button isDisabled={!canSave} onPress={handleSave}>
              <Save aria-hidden className="size-4" />
              {save.isPending ? "Saving…" : "Save draft"}
            </Button>
          ) : null}
        </div>
      </div>

      {isDirty ? (
        <p className="text-sm text-muted">
          Save the draft to preview or publish; both use the last saved revision.
        </p>
      ) : null}

      <FormError>{saveError}</FormError>
      <FormError>{publishError}</FormError>
      <FormError>{previewError}</FormError>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <div className="flex min-w-0 flex-col gap-6">
          <Card>
            <Card.Header>
              <Card.Title>Page</Card.Title>
              <Card.Description>
                The title and the path are part of the page; the title is saved
                with each revision.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-4">
              <TextField
                isDisabled={!canWrite}
                isRequired
                value={editor.title}
                variant="secondary"
                onChange={(title) => update({ title })}
              >
                <Label>Title</Label>
                <Input placeholder="About us" />
              </TextField>

              <form className="flex flex-col gap-2" onSubmit={handleRename}>
                <TextField
                  isDisabled={!canWrite}
                  isRequired
                  value={path}
                  variant="secondary"
                  onChange={setPathState}
                >
                  <Label>Path</Label>
                  <Input placeholder="/about" />
                </TextField>
                {canWrite && path !== data.page.path ? (
                  <div className="flex items-center gap-2">
                    <Button
                      isDisabled={rename.isPending || path.trim() === ""}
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
                        setPathState(data.page.path);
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
              <Card.Title>Blocks</Card.Title>
              <Card.Description>
                The page is this ordered list. Forms are generated from each
                component&apos;s schema.
              </Card.Description>
            </Card.Header>
            <Card.Content>
              <BlockList
                blocks={editor.blocks}
                components={componentsData?.items ?? []}
                formKey={formKey}
                isDisabled={!canWrite}
                onChange={(blocks) => update({ blocks })}
              />
            </Card.Content>
          </Card>

          <Card>
            <Card.Header>
              <Card.Title>SEO</Card.Title>
              <Card.Description>
                The published revision defines the head of the public page.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-4">
              <TextField
                isDisabled={!canWrite}
                value={editor.seo.title}
                variant="secondary"
                onChange={(title) =>
                  update({ seo: { ...editor.seo, title } })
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
                  update({ seo: { ...editor.seo, description } })
                }
              >
                <Label>Meta description</Label>
                <TextArea rows={3} />
              </TextField>
            </Card.Content>
          </Card>

          {canWrite ? (
            <Card>
              <Card.Header>
                <Card.Title>Revision note</Card.Title>
                <Card.Description>
                  Optional, shown next to the revision in the history.
                </Card.Description>
              </Card.Header>
              <Card.Content>
                <TextField
                  value={editor.message}
                  variant="secondary"
                  onChange={(message) => update({ message })}
                >
                  <Label>Note</Label>
                  <Input placeholder="What changed?" />
                </TextField>
              </Card.Content>
            </Card>
          ) : null}
        </div>

        <div className="flex min-w-0 flex-col gap-6">
          <Card>
            <Card.Header>
              <Card.Title>Publishing</Card.Title>
              <Card.Description>
                The draft is private. Publishing moves the public pointer to a
                revision; rollback is instant.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-3 text-sm text-muted">
              <p>
                {data.page.published
                  ? "This page is public."
                  : "This page has never been published."}
              </p>
              {!canWrite && !canPublish ? (
                <p>You can read this page but not change it.</p>
              ) : null}
            </Card.Content>
          </Card>

          <RevisionList
            canPublish={canPublish}
            canWrite={canWrite}
            pageID={pageID}
            publicHost={site?.host}
            publishedRevisionID={data.page.published_revision_id}
            siteID={siteID}
            onLoad={loadRevision}
          />

          {canWrite ? (
            <Card className="border border-danger/40 bg-danger/5">
              <Card.Header>
                <Card.Title className="text-danger">Danger zone</Card.Title>
                <Card.Description>
                  Deleting the page removes its history and the public URL.
                </Card.Description>
              </Card.Header>
              <Card.Content>
                <DeletePageButton
                  page={data.page}
                  siteID={siteID}
                  onDeleted={() => router.push(`/sites/${siteID}/pages`)}
                />
              </Card.Content>
            </Card>
          ) : null}
        </div>
      </div>
    </div>
  );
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

function saveErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.problems && error.problems.length > 0) {
      return error.problems
        .map((problem) => `${problem.pointer}: ${problem.message}`)
        .join("\n");
    }
    return error.message;
  }

  return "Could not save the draft. Try again.";
}
