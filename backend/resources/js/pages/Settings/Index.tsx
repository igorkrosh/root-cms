import { router } from '@inertiajs/react';
import { Card, Label, ListBox, Pagination, SearchField, Select, Table } from '@heroui/react';
import { useEffect, useState } from 'react';

import CreateSettingButton from '@/components/settings/CreateSettingButton';
import DeleteSettingButton from '@/components/settings/DeleteSettingButton';
import EditSettingButton from '@/components/settings/EditSettingButton';
import { pageNumbers } from '@/shared/paths';
import type { SettingList } from '@/shared/types';

interface Props {
    settings: SettingList;
    filters: {
        search: string;
        category: string;
    };
    page: number;
    pageSize: number;
}

export default function Index({ settings, filters, page, pageSize }: Props) {
    const [search, setSearch] = useState(filters.search);
    const [category, setCategory] = useState(filters.category);

    const total = settings.total;
    const totalPages = Math.max(1, Math.ceil(total / pageSize));
    const first = total === 0 ? 0 : (page - 1) * pageSize + 1;
    const last = Math.min(page * pageSize, total);
    const hasFilters = filters.search !== '' || filters.category !== '';

    useEffect(() => {
        if (search === filters.search && category === filters.category) {
            return;
        }

        const timer = window.setTimeout(() => {
            const params: Record<string, string | number> = {};
            const trimmed = search.trim();
            if (trimmed !== '') {
                params.search = trimmed;
            }
            if (category !== '') {
                params.category = category;
            }

            router.get('/settings', params, { preserveScroll: true, preserveState: true, replace: true });
        }, 250);

        return () => window.clearTimeout(timer);
    }, [search, category, filters.search, filters.category]);

    function goTo(next: number) {
        const params: Record<string, string | number> = {};
        if (filters.search !== '') {
            params.search = filters.search;
        }
        if (filters.category !== '') {
            params.category = filters.category;
        }
        if (next > 1) {
            params.offset = (next - 1) * pageSize;
        }

        router.get('/settings', params, { preserveScroll: true, preserveState: true });
    }

    return (
        <div className="flex w-full flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight">Settings</h1>
                    <p className="text-sm text-muted">Workspace-wide settings, grouped by category.</p>
                </div>
                <CreateSettingButton />
            </div>

            <div className="flex flex-wrap items-end gap-4">
                <SearchField
                    className="w-full max-w-sm"
                    name="search"
                    value={search}
                    variant="secondary"
                    onChange={setSearch}
                >
                    <Label>Search</Label>
                    <SearchField.Group>
                        <SearchField.SearchIcon />
                        <SearchField.Input placeholder="Search name or key" />
                        <SearchField.ClearButton />
                    </SearchField.Group>
                </SearchField>

                <div className="w-full max-w-[220px]">
                    <Select
                        value={category === '' ? 'all' : category}
                        variant="secondary"
                        onChange={(value) => setCategory(value === 'all' ? '' : String(value))}
                    >
                        <Label>Category</Label>
                        <Select.Trigger>
                            <Select.Value />
                            <Select.Indicator />
                        </Select.Trigger>
                        <Select.Popover>
                            <ListBox>
                                <ListBox.Item id="all" textValue="All categories">
                                    All categories
                                    <ListBox.ItemIndicator />
                                </ListBox.Item>
                                {settings.categories.map((item) => (
                                    <ListBox.Item key={item} id={item} textValue={item}>
                                        {item}
                                        <ListBox.ItemIndicator />
                                    </ListBox.Item>
                                ))}
                            </ListBox>
                        </Select.Popover>
                    </Select>
                </div>
            </div>

            {settings.items.length === 0 ? (
                <Card>
                    <Card.Header>
                        <Card.Title>{hasFilters ? 'No matching settings' : 'No settings yet'}</Card.Title>
                        <Card.Description>
                            {hasFilters
                                ? 'Try another search or category.'
                                : 'Create the first setting to use it in the application.'}
                        </Card.Description>
                    </Card.Header>
                </Card>
            ) : null}

            {settings.items.length > 0 ? (
                <Card className="p-0">
                    <Table>
                        <Table.ScrollContainer>
                            <Table.Content aria-label="Settings" className="min-w-[900px]">
                                <Table.Header>
                                    <Table.Column className="w-[26%] min-w-[220px]" isRowHeader>
                                        Name
                                    </Table.Column>
                                    <Table.Column className="w-[22%] min-w-[180px]">Key</Table.Column>
                                    <Table.Column className="w-[30%] min-w-[240px]">Value</Table.Column>
                                    <Table.Column className="w-[16%] min-w-[140px]">Category</Table.Column>
                                    <Table.Column className="w-[110px]">
                                        <span className="sr-only">Actions</span>
                                    </Table.Column>
                                </Table.Header>
                                <Table.Body>
                                    {settings.items.map((setting) => (
                                        <Table.Row key={setting.id}>
                                            <Table.Cell className="w-[26%] min-w-[220px]">
                                                <span
                                                    className="block truncate font-medium text-foreground"
                                                    title={setting.name}
                                                >
                                                    {setting.name}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[22%] min-w-[180px]">
                                                <code
                                                    className="block truncate font-mono text-sm text-muted"
                                                    title={setting.key}
                                                >
                                                    {setting.key}
                                                </code>
                                            </Table.Cell>
                                            <Table.Cell className="w-[30%] min-w-[240px]">
                                                <span
                                                    className="block truncate text-sm text-foreground"
                                                    title={setting.value}
                                                >
                                                    {setting.value === '' ? '—' : setting.value}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[16%] min-w-[140px]">
                                                <span className="rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted">
                                                    {setting.category}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[110px]">
                                                <div className="flex justify-end gap-1">
                                                    <EditSettingButton setting={setting} />
                                                    <DeleteSettingButton setting={setting} />
                                                </div>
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
                        Showing {first}–{last} of {total} settings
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
