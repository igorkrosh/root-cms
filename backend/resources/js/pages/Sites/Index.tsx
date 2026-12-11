import { Link } from '@inertiajs/react';
import { Card } from '@heroui/react';

import CreateSiteButton from '@/components/sites/CreateSiteButton';
import type { List, Site } from '@/shared/types';

interface Props {
    sites: List<Site>;
    canManage: boolean;
}

export default function Index({ sites, canManage }: Props) {
    return (
        <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight">Sites</h1>
                    <p className="text-sm text-muted">Every site has its own pages, media and domains.</p>
                </div>
                {canManage ? <CreateSiteButton /> : null}
            </div>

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
