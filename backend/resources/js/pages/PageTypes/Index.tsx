import { Link, router } from '@inertiajs/react';
import { Card, Pagination, Table } from '@heroui/react';
import { Pencil } from 'lucide-react';

import DeleteTypeButton from '@/components/page-types/DeleteTypeButton';
import TypeFormButton from '@/components/page-types/TypeFormButton';
import { pageNumbers } from '@/shared/paths';
import type { List, PageType, PageTypeLayout } from '@/shared/types';

interface Props {
    siteID: string;
    types: List<PageType>;
    layouts: List<PageTypeLayout>;
    canManage: boolean;
    page: number;
    pageSize: number;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

const iconClass =
    'inline-flex size-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-surface-secondary hover:text-foreground';

function formatDate(value: string): string {
    return dateFormat.format(new Date(value));
}

function fieldCount(variables: PageType['variables']): string {
    if (variables.length === 0) {
        return '—';
    }

    return variables.length === 1 ? '1 text field' : `${variables.length} text fields`;
}

export default function Index({ siteID, types, layouts, canManage, page, pageSize }: Props) {
    const total = types.total;
    const totalPages = Math.max(1, Math.ceil(total / pageSize));
    const first = total === 0 ? 0 : (page - 1) * pageSize + 1;
    const last = Math.min(page * pageSize, total);

    function goTo(next: number) {
        router.get(
            `/sites/${siteID}/page-types`,
            { offset: (next - 1) * pageSize },
            { preserveScroll: true, preserveState: true },
        );
    }

    return (
        <div className="flex w-full flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight">Types</h1>
                    <p className="text-sm text-muted">
                        A type names the layout a page renders through and the text fields its versions fill.
                    </p>
                </div>
                {canManage ? <TypeFormButton layouts={layouts} siteID={siteID} /> : null}
            </div>

            {types.items.length === 0 ? (
                <Card>
                    <Card.Header>
                        <Card.Title>No types yet</Card.Title>
                        <Card.Description>
                            {canManage
                                ? 'Create a type such as News to give its pages content fields.'
                                : 'Ask an administrator to create a page type.'}
                        </Card.Description>
                    </Card.Header>
                </Card>
            ) : (
                <Card className="p-0">
                    <Table>
                        <Table.ScrollContainer>
                            <Table.Content aria-label="Types" className="min-w-[820px]">
                                <Table.Header>
                                    <Table.Column isRowHeader>Type</Table.Column>
                                    <Table.Column className="w-[180px]">Layout</Table.Column>
                                    <Table.Column className="w-[140px]">Text fields</Table.Column>
                                    <Table.Column className="w-[180px]">Updated</Table.Column>
                                    <Table.Column className="w-[100px]">
                                        <span className="sr-only">Actions</span>
                                    </Table.Column>
                                </Table.Header>
                                <Table.Body>
                                    {types.items.map((type) => (
                                        <Table.Row key={type.id}>
                                            <Table.Cell>
                                                <span className="font-medium text-foreground">{type.name}</span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[180px]">
                                                <code className="text-sm text-muted">{type.layout}</code>
                                            </Table.Cell>
                                            <Table.Cell className="w-[140px]">
                                                <span className="text-sm text-muted">{fieldCount(type.variables)}</span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[180px]">
                                                <span className="whitespace-nowrap text-sm text-muted">
                                                    {formatDate(type.updated_at)}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[100px]">
                                                {canManage ? (
                                                    <div className="flex items-center justify-end gap-1">
                                                        <Link
                                                            aria-label={`Edit ${type.name}`}
                                                            className={iconClass}
                                                            href={`/sites/${siteID}/page-types/${type.id}`}
                                                            title="Edit"
                                                        >
                                                            <Pencil aria-hidden className="size-4" />
                                                        </Link>
                                                        <DeleteTypeButton iconOnly siteID={siteID} type={type} />
                                                    </div>
                                                ) : null}
                                            </Table.Cell>
                                        </Table.Row>
                                    ))}
                                </Table.Body>
                            </Table.Content>
                        </Table.ScrollContainer>
                    </Table>
                </Card>
            )}

            {totalPages > 1 ? (
                <Pagination>
                    <Pagination.Summary>
                        Showing {first}–{last} of {total} types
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
