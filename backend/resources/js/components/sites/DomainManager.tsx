import { Form } from '@inertiajs/react';
import { Button, Card, Input, Label, TextField } from '@heroui/react';
import { Trash2 } from 'lucide-react';

import FormError from '@/components/FormError';
import type { Domain, List, Site } from '@/shared/types';

/** The domains of a site: list, add, remove. The oldest one is primary. */
export default function DomainManager({
    site,
    domains,
    canManage,
}: {
    site: Site;
    domains: List<Domain>;
    canManage: boolean;
}) {
    return (
        <Card>
            <Card.Header>
                <Card.Title>Domains</Card.Title>
                <Card.Description>
                    The oldest domain is the primary one; it is the address the site opens on.
                </Card.Description>
            </Card.Header>

            <Card.Content className="flex flex-col gap-4">
                <ul className="flex flex-col divide-y divide-border">
                    {domains.items.map((domain) => (
                        <li key={domain.host} className="flex items-center gap-3 py-2">
                            <span className="min-w-0 flex-1 truncate text-sm text-foreground">{domain.host}</span>
                            {domain.host === site.host ? (
                                <span className="rounded-full bg-accent-soft px-2 py-0.5 text-xs font-medium text-accent-soft-foreground">
                                    Primary
                                </span>
                            ) : null}
                            {canManage && domains.items.length > 1 ? (
                                <Form
                                    action={`/sites/${site.id}/domains/${encodeURIComponent(domain.host)}`}
                                    method="delete"
                                >
                                    {({ processing }) => (
                                        <Button
                                            isDisabled={processing}
                                            isIconOnly
                                            aria-label={`Remove ${domain.host}`}
                                            className="text-danger"
                                            size="sm"
                                            type="submit"
                                            variant="ghost"
                                        >
                                            <Trash2 aria-hidden className="size-4" />
                                        </Button>
                                    )}
                                </Form>
                            ) : null}
                        </li>
                    ))}
                </ul>

                {canManage ? (
                    <Form
                        action={`/sites/${site.id}/domains`}
                        className="flex flex-col gap-3 sm:flex-row sm:items-end"
                        method="post"
                        resetOnSuccess
                    >
                        {({ errors, processing }) => (
                            <>
                                <TextField className="flex-1" isRequired name="host" variant="secondary">
                                    <Label>Add domain</Label>
                                    <Input placeholder="blog.example.com" />
                                    <FormError>{errors.host}</FormError>
                                </TextField>
                                <Button isDisabled={processing} type="submit">
                                    {processing ? 'Adding…' : 'Add'}
                                </Button>
                            </>
                        )}
                    </Form>
                ) : null}
            </Card.Content>
        </Card>
    );
}
