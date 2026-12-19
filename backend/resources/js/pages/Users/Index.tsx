import { router } from '@inertiajs/react';
import { Card, Pagination, Table } from '@heroui/react';

import CreateUserButton from '@/components/users/CreateUserButton';
import EditUserButton from '@/components/users/EditUserButton';
import { pageNumbers } from '@/shared/paths';
import type { List, UserAccount } from '@/shared/types';

interface Props {
    users: List<UserAccount>;
    page: number;
    pageSize: number;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

function formatDate(value: string): string {
    return dateFormat.format(new Date(value));
}

function roleLabel(role: string): string {
    switch (role) {
        case 'admin':
            return 'Administrator';
        case 'user':
            return 'User';
        default:
            return role;
    }
}

function roleClass(role: string): string {
    return role === 'admin'
        ? 'rounded-full bg-accent-soft px-2 py-0.5 text-xs font-medium text-accent-soft-foreground'
        : 'rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted';
}

export default function Index({ users, page, pageSize }: Props) {
    const total = users.total;
    const totalPages = Math.max(1, Math.ceil(total / pageSize));
    const first = total === 0 ? 0 : (page - 1) * pageSize + 1;
    const last = Math.min(page * pageSize, total);

    function goTo(next: number) {
        router.get('/users', { offset: (next - 1) * pageSize }, { preserveScroll: true, preserveState: true });
    }

    return (
        <div className="flex w-full flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight">Users</h1>
                    <p className="text-sm text-muted">
                        Administrators manage the panel; users are accounts for the public site.
                    </p>
                </div>
                <CreateUserButton />
            </div>

            {users.items.length === 0 ? (
                <Card>
                    <Card.Header>
                        <Card.Title>No users yet</Card.Title>
                        <Card.Description>Create the first account and choose its role.</Card.Description>
                    </Card.Header>
                </Card>
            ) : null}

            {users.items.length > 0 ? (
                <Card className="p-0">
                    <Table>
                        <Table.ScrollContainer>
                            <Table.Content aria-label="Users" className="min-w-[760px]">
                                <Table.Header>
                                    <Table.Column className="w-[45%] min-w-[260px]" isRowHeader>
                                        Email
                                    </Table.Column>
                                    <Table.Column className="w-[180px]">Role</Table.Column>
                                    <Table.Column className="w-[120px]">Status</Table.Column>
                                    <Table.Column className="w-[180px]">Updated</Table.Column>
                                    <Table.Column className="w-[110px]">
                                        <span className="sr-only">Actions</span>
                                    </Table.Column>
                                </Table.Header>
                                <Table.Body>
                                    {users.items.map((user) => (
                                        <Table.Row key={user.id}>
                                            <Table.Cell className="w-[45%] min-w-[260px]">
                                                <span
                                                    className="block truncate font-medium text-foreground"
                                                    title={user.email}
                                                >
                                                    {user.email}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[180px]">
                                                <span className={roleClass(user.role)}>{roleLabel(user.role)}</span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[120px]">
                                                {user.is_active ? (
                                                    <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                                                        Active
                                                    </span>
                                                ) : (
                                                    <span className="rounded-full bg-danger/10 px-2 py-0.5 text-xs font-medium text-danger">
                                                        Blocked
                                                    </span>
                                                )}
                                            </Table.Cell>
                                            <Table.Cell className="w-[180px]">
                                                <span className="whitespace-nowrap text-sm text-muted">
                                                    {formatDate(user.updated_at)}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[110px]">
                                                <EditUserButton user={user} />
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
                        Showing {first}–{last} of {total} users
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
