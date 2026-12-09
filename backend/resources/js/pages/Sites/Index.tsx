import { Form, Link } from '@inertiajs/react';
import { Button, Card, Input, Label, TextField } from '@heroui/react';
import FormError from '../../components/FormError';

interface Site {
    id: string;
    name: string;
    host: string;
}

interface Props {
    sites: {
        items: Site[];
        total: number;
    };
    canManage: boolean;
}

export default function Index({ sites, canManage }: Props) {
    return (
        <div className="flex flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight">Sites</h1>
                    <p className="text-sm text-muted">Every site has its own pages, media and domains.</p>
                </div>
            </div>

            {canManage ? (
                <Card>
                    <Card.Header>
                        <Card.Title>New site</Card.Title>
                        <Card.Description>
                            The site opens on its primary domain. More domains can be added later.
                        </Card.Description>
                    </Card.Header>
                    <Card.Content>
                        <Form action="/sites" className="flex flex-col gap-4" method="post">
                            {({ errors, processing }) => (
                                <>
                                    <TextField isRequired name="name" variant="secondary">
                                        <Label>Name</Label>
                                        <Input placeholder="Site A" />
                                        <FormError>{errors.name}</FormError>
                                    </TextField>
                                    <TextField isRequired name="host" variant="secondary">
                                        <Label>Primary domain</Label>
                                        <Input placeholder="site-a.localhost" />
                                        <FormError>{errors.host}</FormError>
                                    </TextField>
                                    <div className="flex justify-end">
                                        <Button isDisabled={processing} type="submit">
                                            {processing ? 'Creating…' : 'Create site'}
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </Card.Content>
                </Card>
            ) : null}

            {sites.items.length === 0 ? (
                <Card>
                    <Card.Header>
                        <Card.Title>No sites yet</Card.Title>
                        <Card.Description>
                            {canManage
                                ? 'Create the first site to start building pages.'
                                : 'Ask an administrator to add you to a site.'}
                        </Card.Description>
                    </Card.Header>
                </Card>
            ) : null}

            <ul className="flex flex-col gap-3">
                {sites.items.map((site) => (
                    <li key={site.id}>
                        <Link className="block" href={`/sites/${site.id}`}>
                            <Card className="transition-colors hover:bg-surface-secondary">
                                <Card.Header>
                                    <Card.Title>{site.name}</Card.Title>
                                    <Card.Description>{site.host}</Card.Description>
                                </Card.Header>
                            </Card>
                        </Link>
                    </li>
                ))}
            </ul>
        </div>
    );
}
