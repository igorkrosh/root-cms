"use client";

import { Card, Pagination, Table } from "@heroui/react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";

import { useSession } from "@/features/auth";
import { usePageTemplates } from "@/features/content";
import {
  CreatePageButton,
  PAGE_SIZE,
  PageActions,
  PERMISSION_CONTENT_WRITE,
  pageNumbers,
  usePages,
} from "@/features/page";
import { useSite } from "@/features/site";
import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";
import { initial } from "@/shared/ui/initial";

export default function Pages({ siteID }: { siteID: string }) {
  const router = useRouter();
  const { data: session } = useSession();
  const { data: site } = useSite(siteID);
  const [page, setPage] = useState(1);
  const { data, error, isPending } = usePages(siteID, page);
  const { data: templates } = usePageTemplates(siteID, 1, 100);

  const canWrite = session?.permissions.includes(PERMISSION_CONTENT_WRITE) ?? false;
  const total = data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));
  const pages = data?.items ?? [];
  const first = total === 0 ? 0 : (page - 1) * PAGE_SIZE + 1;
  const last = Math.min(page * PAGE_SIZE, total);

  return (
    <div className="flex w-full flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight">Pages</h1>
          <p className="text-sm text-muted">
            Versions are mutable and shared. A page rolls out one of them at its
            public path.
          </p>
        </div>
        {canWrite ? (
          <CreatePageButton
            siteID={siteID}
            templates={templates?.items ?? []}
            onCreated={(detail) =>
              router.push(`/sites/${siteID}/pages/${detail.page.id}`)
            }
          />
        ) : null}
      </div>

      {isPending ? (
        <p className="text-sm text-muted" role="status">
          Loading…
        </p>
      ) : null}

      {error ? <FormError>{pagesError(error)}</FormError> : null}

      {data && pages.length === 0 ? (
        <Card>
          <Card.Header>
            <Card.Title>No pages yet</Card.Title>
            <Card.Description>
              Create the first page; it stays private until you publish it.
            </Card.Description>
          </Card.Header>
        </Card>
      ) : null}

      {pages.length > 0 ? (
        <Card className="p-0">
          <Table>
            <Table.ScrollContainer>
              <Table.Content aria-label="Pages" className="min-w-[900px]">
                <Table.Header>
                  <Table.Column className="w-[45%] min-w-[320px]" isRowHeader>
                    Page
                  </Table.Column>
                  <Table.Column className="w-[120px]">Status</Table.Column>
                  <Table.Column className="w-[180px]">Updated</Table.Column>
                  <Table.Column className="w-[220px]">Author</Table.Column>
                  <Table.Column className="w-[150px]">
                    <span className="sr-only">Actions</span>
                  </Table.Column>
                </Table.Header>
                <Table.Body>
                  {pages.map((item) => {
                    const href = `/sites/${siteID}/pages/${item.id}`;

                    return (
                      <Table.Row key={item.id}>
                        <Table.Cell className="w-[45%] min-w-[320px]">
                          <Link
                            className="block truncate font-medium text-foreground"
                            href={href}
                            title={item.title}
                          >
                            {item.title}
                          </Link>
                          <div className="truncate text-xs text-muted">{item.path}</div>
                        </Table.Cell>
                        <Table.Cell className="w-[120px]">
                          <span className={statusClass(item.status)}>
                            {statusLabel(item.status)}
                          </span>
                        </Table.Cell>
                        <Table.Cell className="w-[180px]">
                          <span className="whitespace-nowrap text-sm text-muted">
                            {formatDate(item.updated_at)}
                          </span>
                        </Table.Cell>
                        <Table.Cell className="w-[220px]">
                          {item.author ? (
                            <div className="flex min-w-0 items-center gap-2">
                              <span
                                aria-hidden
                                className="flex size-7 shrink-0 items-center justify-center rounded-full bg-default text-xs font-semibold text-foreground"
                              >
                                {initial(item.author.email)}
                              </span>
                              <span
                                className="truncate text-sm text-muted"
                                title={item.author.email}
                              >
                                {item.author.email}
                              </span>
                            </div>
                          ) : (
                            <span className="text-sm text-muted">—</span>
                          )}
                        </Table.Cell>
                        <Table.Cell className="w-[150px]">
                          <PageActions
                            page={item}
                            publicHost={site?.host}
                            siteID={siteID}
                          />
                        </Table.Cell>
                      </Table.Row>
                    );
                  })}
                </Table.Body>
              </Table.Content>
            </Table.ScrollContainer>
          </Table>
        </Card>
      ) : null}

      {totalPages > 1 ? (
        <Pagination>
          <Pagination.Summary>
            Showing {first}–{last} of {total} pages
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
                  <Pagination.Link
                    isActive={value === page}
                    onPress={() => setPage(value)}
                  >
                    {value}
                  </Pagination.Link>
                </Pagination.Item>
              ),
            )}

            <Pagination.Item>
              <Pagination.Next
                isDisabled={page === totalPages}
                onPress={() =>
                  setPage((current) => Math.min(totalPages, current + 1))
                }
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

const dateFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short",
});

function formatDate(value: string): string {
  return dateFormat.format(new Date(value));
}

function statusLabel(status: string): string {
  switch (status) {
    case "published":
      return "Published";
    case "hidden":
      return "Hidden";
    default:
      return "Draft";
  }
}

function statusClass(status: string): string {
  switch (status) {
    case "published":
      return "rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground";
    case "hidden":
      return "rounded-full bg-warning-soft px-2 py-0.5 text-xs font-medium text-warning-soft-foreground";
    default:
      return "rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted";
  }
}

function pagesError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 404) {
      return "The site does not exist or you are not a member of it.";
    }
    return error.message;
  }

  return "Could not load the pages. Try again.";
}
