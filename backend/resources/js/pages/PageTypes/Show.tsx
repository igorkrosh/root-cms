import { Card } from '@heroui/react';

import DeleteTypeButton from '@/components/page-types/DeleteTypeButton';
import TypeForm from '@/components/page-types/TypeForm';
import type { List, PageType, PageTypeLayout } from '@/shared/types';

interface Props {
    siteID: string;
    type: PageType;
    layouts: List<PageTypeLayout>;
    canManage: boolean;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

export default function Show({ siteID, type, layouts, canManage }: Props) {
    return (
        <div className="flex w-full flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="min-w-0 space-y-1">
                    <h1 className="truncate text-2xl font-semibold tracking-tight">{type.name}</h1>
                    <div className="flex flex-wrap items-center gap-2 text-sm text-muted">
                        <span>
                            Layout <code className="text-foreground">{type.layout}</code>
                        </span>
                        <span>· Updated {dateFormat.format(new Date(type.updated_at))}</span>
                    </div>
                </div>
                {canManage ? <DeleteTypeButton iconOnly siteID={siteID} type={type} /> : null}
            </div>

            {canManage ? null : <p className="text-sm text-muted">Only an administrator can edit page types.</p>}

            <Card>
                <Card.Header>
                    <Card.Title>Type</Card.Title>
                    <Card.Description>
                        Pages of this type render through its layout and ask editors for these text fields.
                    </Card.Description>
                </Card.Header>
                <Card.Content>
                    <TypeForm canManage={canManage} layouts={layouts} siteID={siteID} type={type} />
                </Card.Content>
            </Card>
        </div>
    );
}
