import { Card } from '@heroui/react';

import DeleteTypeButton from '@/components/page-types/DeleteTypeButton';
import TypeFormButton from '@/components/page-types/TypeFormButton';
import type { List, PageType, PageTypeLayout } from '@/shared/types';

interface Props {
    siteID: string;
    types: List<PageType>;
    layouts: List<PageTypeLayout>;
    canManage: boolean;
}

export default function Index({ siteID, types, layouts, canManage }: Props) {
    return (
        <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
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
            ) : null}

            <ul className="flex flex-col gap-3">
                {types.items.map((type) => (
                    <li key={type.id}>
                        <Card>
                            <Card.Header>
                                <div className="flex flex-wrap items-start justify-between gap-3">
                                    <div className="min-w-0 space-y-1">
                                        <Card.Title>{type.name}</Card.Title>
                                        <Card.Description>
                                            Layout <code className="text-foreground">{type.layout}</code> ·{' '}
                                            {type.variables.length === 1
                                                ? '1 text field'
                                                : `${type.variables.length} text fields`}
                                        </Card.Description>
                                    </div>
                                    {canManage ? (
                                        <div className="flex items-center gap-2">
                                            <TypeFormButton layouts={layouts} siteID={siteID} type={type} />
                                            <DeleteTypeButton siteID={siteID} type={type} />
                                        </div>
                                    ) : null}
                                </div>
                            </Card.Header>
                            {type.variables.length > 0 ? (
                                <Card.Content>
                                    <ul className="flex flex-wrap gap-2">
                                        {type.variables.map((variable) => (
                                            <li
                                                className="rounded-full bg-default px-2 py-0.5 text-xs text-muted"
                                                key={variable.key}
                                            >
                                                <span className="text-foreground">{variable.label}</span> ·{' '}
                                                {variable.key}
                                            </li>
                                        ))}
                                    </ul>
                                </Card.Content>
                            ) : null}
                        </Card>
                    </li>
                ))}
            </ul>
        </div>
    );
}
