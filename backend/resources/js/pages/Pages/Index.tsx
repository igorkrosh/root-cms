import { Link, router, usePage } from '@inertiajs/react';
import { Card, Pagination, Table } from '@heroui/react';

import CreatePageButton from '@/components/pages/CreatePageButton';
import PageActions from '@/components/pages/PageActions';
import { pageNumbers } from '@/shared/paths';
import type { List, Page, SharedProps } from '@/shared/types';
import { initial } from '@/shared/ui/initial';

interface Props {
    siteID: string;
    pages: List<Page>;
    page: number;
    pageSize: number;
    canWrite: boolean;
    canPublish: boolean;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

function formatDate(value: string): string {
    return dateFormat.format(new Date(value));
}

function statusLabel(status: Page['status']): string {
    switch (status) {
        case 'published':
            return 'Published';
        case 'hidden':
            return 'Hidden';
        default:
            return 'Draft';
    }
}

function statusClass(status: Page['status']): string {
    switch (status) {
        case 'published':
            return 'rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground';
        case 'hidden':
            return 'rounded-full bg-warning-soft px-2 py-0.5 text-xs font-medium text-warning-soft-foreground';
        default:
            return 'rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted';
    }
}

export default function Index({ siteID, pages, page, pageSize, canWrite }: Props) {
    const { panelSites } = usePage<SharedProps>().props;
    const publicHost = panelSites?.find((site) => site.id === siteID)?.host;

    const total = pages.total;
    const totalPages = Math.max(1, Math.ceil(total / pageSize));
    const first = total === 0 ? 0 : (page - 1) * pageSize + 1;
    const last = Math.min(page * pageSize, total);

    function goTo(next: number) {
        router.get(
            `/sites/${siteID}/pages`,
            { offset: (next - 1) * pageSize },
            { preserveScroll: true, preserveState: true },
        );
    }

    return (
        <div className="flex w-full flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight">Pages</h1>
                    <p className="text-sm text-muted">
                        Versions are mutable and shared. A page rolls out one of them at its public path.
                    </p>
                </div>
                {canWrite ? <CreatePageButton siteID={siteID} /> : null}
            </div>

            {pages.items.length === 0 ? (
                <Card>
                    <Card.Header>
                        <Card.Title>No pages yet</Card.Title>
                        <Card.Description>
                            Create the first page; it stays private until you publish it.
                        </Card.Description>
                    </Card.Header>
                </Card>
            ) : null}

            {pages.items.length > 0 ? (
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
                                    {pages.items.map((item) => (
                                        <Table.Row key={item.id}>
                                            <Table.Cell className="w-[45%] min-w-[320px]">
                                                <Link
                                                    className="block truncate font-medium text-foreground"
                                                    href={`/sites/${siteID}/pages/${item.id}`}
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
                                                <PageActions page={item} publicHost={publicHost} siteID={siteID} />
                                            </Table.Cell>
                                        </Table.Row>
                                    ))}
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
                            <Pagination.Previous isDisabled={page === 1} onPress={() => goTo(page - 1)}>
                                <Pagination.PreviousIcon />
                                <span>Previous</span>
                            </Pagination.Previous>
                        </Pagination.Item>

                        {pageNumbers(page, totalPages).map((value, index) =>
                            value === 'ellipsis' ? (
                                <Pagination.Item key={`ellipsis-${index}`}>
                                    <Pagination.Ellipsis />
                                </Pagination.Item>
                            ) : (
                                <Pagination.Item key={value}>
                                    <Pagination.Link isActive={value === page} onPress={() => goTo(value)}>
                                        {value}
                                    </Pagination.Link>
                                </Pagination.Item>
                            ),
                        )}

                        <Pagination.Item>
                            <Pagination.Next isDisabled={page === totalPages} onPress={() => goTo(page + 1)}>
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
