import { Form, Link } from '@inertiajs/react';
import { Button, Card, Input, Label, TextField } from '@heroui/react';
import { Trash2 } from 'lucide-react';
import FormError from '../../components/FormError';

interface Site {
    id: string;
    name: string;
    host: string;
}

interface Domain {
    host: string;
}

interface Props {
    site: Site;
    domains: {
        items: Domain[];
        total: number;
    };
    canManage: boolean;
}

export default function Show({ site, domains, canManage }: Props) {
    const path = `/sites/${site.id}`;

    return (
        <div className="flex flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <Link className="text-sm text-muted hover:text-foreground" href="/sites">
                        Sites
                    </Link>
                    <h1 className="text-2xl font-semibold tracking-tight">{site.name}</h1>
                    <p className="text-sm text-muted">{site.host}</p>
                </div>
                <Link
                    className="rounded-md bg-accent px-3 py-1.5 text-sm font-medium text-accent-foreground hover:bg-accent-hover"
                    href={`/sites/${site.id}/pages`}
                >
                    Pages
                </Link>
            </div>

            {canManage ? (
                <Card>
                    <Card.Header>
                        <Card.Title>Settings</Card.Title>
                    </Card.Header>
                    <Card.Content>
                        <Form action={path} className="flex flex-col gap-4" method="patch">
                            {({ errors, processing }) => (
                                <>
                                    <TextField isRequired name="name" variant="secondary">
                                        <Label>Name</Label>
                                        <Input defaultValue={site.name} placeholder="Site A" />
                                        <FormError>{errors.name}</FormError>
                                    </TextField>
                                    <div className="flex justify-end">
                                        <Button isDisabled={processing} type="submit">
                                            {processing ? 'Saving…' : 'Save'}
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </Card.Content>
                </Card>
            ) : null}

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
                                    <Form action={`${path}/domains/${encodeURIComponent(domain.host)}`} method="delete">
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
                            action={`${path}/domains`}
                            className="flex flex-col gap-3 sm:flex-row sm:items-end"
                            method="post"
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

            {canManage ? (
                <Card className="border border-danger/40 bg-danger/5">
                    <Card.Header>
                        <Card.Title className="text-danger">Danger zone</Card.Title>
                        <Card.Description>
                            Deleting a site removes its domains and all content. This cannot be undone.
                        </Card.Description>
                    </Card.Header>
                    <Card.Content>
                        <Form
                            action={path}
                            method="delete"
                            onSubmit={(event) => {
                                if (!window.confirm(`Delete ${site.name}? This cannot be undone.`)) {
                                    event.preventDefault();
                                }
                            }}
                        >
                            {({ processing }) => (
                                <Button isDisabled={processing} type="submit" variant="danger">
                                    {processing ? 'Deleting…' : 'Delete site'}
                                </Button>
                            )}
                        </Form>
                    </Card.Content>
                </Card>
            ) : null}
        </div>
    );
}
