"use client";

import {
  Button,
  Card,
  Form,
  Input,
  Label,
  Modal,
  Pagination,
  Table,
  TextField,
  useOverlayState,
} from "@heroui/react";
import { LayoutTemplate, Pencil, Plus } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";

import { useSession } from "@/features/auth";
import {
  TEMPLATES_PAGE_SIZE,
  useCreatePageTemplate,
  usePageTemplates,
} from "@/features/content";
import { PERMISSION_CONTENT_WRITE } from "@/features/page";
import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

export default function Templates({ siteID }: { siteID: string }) {
  const { data: session } = useSession();
  const canWrite = session?.permissions.includes(PERMISSION_CONTENT_WRITE) ?? false;

  const [page, setPage] = useState(1);
  const { data, error, isPending } = usePageTemplates(siteID, page);

  const templates = data?.items ?? [];
  const total = data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / TEMPLATES_PAGE_SIZE));
  const first = total === 0 ? 0 : (page - 1) * TEMPLATES_PAGE_SIZE + 1;
  const last = Math.min(page * TEMPLATES_PAGE_SIZE, total);

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <h1 className="flex items-center gap-2 text-2xl font-semibold tracking-tight">
            <LayoutTemplate aria-hidden className="size-5" />
            Templates
          </h1>
          <p className="max-w-2xl text-sm text-muted">
            A page template fixes which blocks a page has and in what order.
            Pages fill the content; saving a template adds a version and leaves
            the pages unchanged until an explicit roll-out.
          </p>
        </div>
        {canWrite ? <NewTemplateButton siteID={siteID} /> : null}
      </div>

      {isPending ? (
        <p className="text-sm text-muted" role="status">
          Loading…
        </p>
      ) : null}
      {error ? (
        <FormError>Could not load the templates. Try again.</FormError>
      ) : null}

      {templates.length > 0 ? (
        <Table>
          <Table.ScrollContainer>
            <Table.Content aria-label="Templates" className="min-w-[640px]">
              <Table.Header>
                <Table.Column className="w-[45%]" isRowHeader>
                  Template
                </Table.Column>
                <Table.Column className="w-[160px]">Layout</Table.Column>
                <Table.Column className="w-[180px]">Updated</Table.Column>
                <Table.Column className="w-[100px]">
                  <span className="sr-only">Actions</span>
                </Table.Column>
              </Table.Header>
              <Table.Body>
                {templates.map((template) => (
                  <Table.Row key={template.id}>
                    <Table.Cell>
                      <Link
                        className="font-medium text-foreground hover:underline"
                        href={`/sites/${siteID}/templates/${template.id}`}
                      >
                        {template.name}
                      </Link>
                    </Table.Cell>
                    <Table.Cell>
                      <span className="font-mono text-xs text-muted">
                        {template.layout}
                      </span>
                    </Table.Cell>
                    <Table.Cell>
                      <span className="whitespace-nowrap text-sm text-muted">
                        {formatDate(template.updated_at)}
                      </span>
                    </Table.Cell>
                    <Table.Cell>
                      <div className="flex items-center justify-end">
                        <Link
                          aria-label="Edit template"
                          className="inline-flex size-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-surface-secondary hover:text-foreground"
                          href={`/sites/${siteID}/templates/${template.id}`}
                        >
                          <Pencil aria-hidden className="size-4" />
                        </Link>
                      </div>
                    </Table.Cell>
                  </Table.Row>
                ))}
              </Table.Body>
            </Table.Content>
          </Table.ScrollContainer>
        </Table>
      ) : null}

      {!isPending && !error && templates.length === 0 ? (
        <Card>
          <Card.Header>
            <Card.Title>No templates yet</Card.Title>
            <Card.Description>
              A template is a fixed set of slots: a news article, a landing page,
              a legal page. Create one, add the slots in order, then create pages
              from it.
            </Card.Description>
          </Card.Header>
        </Card>
      ) : null}

      {totalPages > 1 ? (
        <Pagination>
          <Pagination.Summary>
            Showing {first}–{last} of {total} templates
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
    </div>
  );
}

function NewTemplateButton({ siteID }: { siteID: string }) {
  const router = useRouter();
  const state = useOverlayState();
  const create = useCreatePageTemplate(siteID);
  const [name, setName] = useState("");
  const [error, setError] = useState<string | null>(null);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);

    create.mutate(
      { name, layout: "base", blocks: [] },
      {
        onSuccess: (template) => {
          state.close();
          router.push(`/sites/${siteID}/templates/${template.id}`);
        },
        onError: (cause) => setError(templateErrorMessage(cause)),
      },
    );
  }

  return (
    <>
      <Button onPress={state.open}>
        <Plus aria-hidden className="size-4" />
        New template
      </Button>

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>New template</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                The template starts empty; add slots in its editor.
              </p>
            </Modal.Header>
            <Modal.Body>
              <Form className="flex flex-col gap-4" onSubmit={handleSubmit}>
                <TextField isRequired value={name} variant="secondary" onChange={setName}>
                  <Label>Template name</Label>
                  <Input autoFocus maxLength={120} placeholder="News article" />
                </TextField>
                <FormError>{error}</FormError>
                <div className="flex justify-end gap-2">
                  <Button slot="close" type="button" variant="secondary">
                    Cancel
                  </Button>
                  <Button
                    isDisabled={create.isPending || name.trim() === ""}
                    type="submit"
                  >
                    {create.isPending ? "Creating…" : "Create template"}
                  </Button>
                </div>
              </Form>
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

function templateErrorMessage(cause: unknown): string {
  if (cause instanceof ApiError) {
    switch (cause.code) {
      case "name_taken":
        return "A template with this name already exists.";
      case "invalid_name":
        return "The template name is required and at most 120 characters.";
      case "invalid_layout":
        return "The layout is not available in this theme.";
      case "forbidden":
        return "You do not have permission to create templates.";
      default:
        return cause.message;
    }
  }

  return "Could not save the template. Try again.";
}
