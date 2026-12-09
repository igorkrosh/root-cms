import { Form, Link } from '@inertiajs/react';
import { Button, Card, Input, Label, TextField } from '@heroui/react';
import FormError from '../../components/FormError';

interface Page {
    id: string;
    path: string;
    title: string;
    status: 'draft' | 'published' | 'hidden';
}

interface Props {
    siteID: string;
    pages: {
        items: Page[];
        total: number;
    };
    canWrite: boolean;
}

const statusLabels: Record<Page['status'], string> = {
    draft: 'Draft',
    published: 'Published',
    hidden: 'Hidden',
};

export default function Index({ siteID, pages, canWrite }: Props) {
    return (
        <div className="flex flex-col gap-6">
            <div className="space-y-1">
                <Link className="text-sm text-muted hover:text-foreground" href={`/sites/${siteID}`}>
                    Site
                </Link>
                <h1 className="text-2xl font-semibold tracking-tight">Pages</h1>
                <p className="text-sm text-muted">
                    A page is its public path and one or more versions. Nothing is public until a version is published.
                </p>
            </div>

            {canWrite ? (
                <Card>
                    <Card.Header>
                        <Card.Title>New page</Card.Title>
                    </Card.Header>
                    <Card.Content>
                        <Form action={`/sites/${siteID}/pages`} className="flex flex-col gap-4" method="post">
                            {({ errors, processing }) => (
                                <>
                                    <TextField isRequired name="path" variant="secondary">
                                        <Label>Path</Label>
                                        <Input placeholder="/about" />
                                        <FormError>{errors.path}</FormError>
                                    </TextField>
                                    <TextField isRequired name="title" variant="secondary">
                                        <Label>Title</Label>
                                        <Input placeholder="About us" />
                                        <FormError>{errors.title}</FormError>
                                    </TextField>
                                    <div className="flex justify-end">
                                        <Button isDisabled={processing} type="submit">
                                            {processing ? 'Creating…' : 'Create page'}
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </Card.Content>
                </Card>
            ) : null}

            {pages.items.length === 0 ? (
                <Card>
                    <Card.Header>
                        <Card.Title>No pages yet</Card.Title>
                        <Card.Description>
                            {canWrite ? 'Create the first page to start writing.' : 'The site has no pages yet.'}
                        </Card.Description>
                    </Card.Header>
                </Card>
            ) : null}

            <ul className="flex flex-col gap-3">
                {pages.items.map((page) => (
                    <li key={page.id}>
                        <Link className="block" href={`/sites/${siteID}/pages/${page.id}`}>
                            <Card className="transition-colors hover:bg-surface-secondary">
                                <Card.Header className="flex items-start justify-between gap-3">
                                    <div className="space-y-1">
                                        <Card.Title>{page.title}</Card.Title>
                                        <Card.Description>{page.path}</Card.Description>
                                    </div>
                                    <span className="rounded-full bg-surface-secondary px-2 py-0.5 text-xs text-muted">
                                        {statusLabels[page.status]}
                                    </span>
                                </Card.Header>
                            </Card>
                        </Link>
                    </li>
                ))}
            </ul>
        </div>
    );
}
