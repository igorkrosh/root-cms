import { Card } from '@heroui/react';
import { TriangleAlert } from 'lucide-react';

import DeleteSiteButton from '@/components/sites/DeleteSiteButton';
import DomainManager from '@/components/sites/DomainManager';
import EditSiteButton from '@/components/sites/EditSiteButton';
import type { Domain, List, Site } from '@/shared/types';

interface Props {
    site: Site;
    domains: List<Domain>;
    canManage: boolean;
}

export default function Show({ site, domains, canManage }: Props) {
    return (
        <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight">{site.name}</h1>
                    <p className="text-sm text-muted">{site.host}</p>
                </div>
                {canManage ? <EditSiteButton site={site} /> : null}
            </div>

            <DomainManager canManage={canManage} domains={domains} site={site} />

            {canManage ? (
                <Card className="border border-danger/40 bg-danger/5">
                    <Card.Header>
                        <Card.Title className="flex items-center gap-2 text-danger">
                            <TriangleAlert aria-hidden className="size-4" />
                            Danger zone
                        </Card.Title>
                        <Card.Description>
                            Deleting a site removes its domains and all content. This cannot be undone.
                        </Card.Description>
                    </Card.Header>
                    <Card.Content>
                        <DeleteSiteButton site={site} />
                    </Card.Content>
                </Card>
            ) : null}
        </div>
    );
}
