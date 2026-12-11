import { Form, Link } from '@inertiajs/react';
import { Button } from '@heroui/react';
import { ExternalLink, Eye, EyeOff, Pencil } from 'lucide-react';

import type { Page } from '@/shared/types';
import DeletePageButton from './DeletePageButton';

const iconClass =
    'inline-flex size-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-surface-secondary hover:text-foreground';

/** Row actions: edit, open publicly, hide or show, and delete. */
export default function PageActions({ siteID, page, publicHost }: { siteID: string; page: Page; publicHost?: string }) {
    const editHref = `/sites/${siteID}/pages/${page.id}`;
    const publicHref = page.status === 'published' && publicHost ? `https://${publicHost}${page.path}` : null;
    const canHide = page.status === 'published';
    const canShow = page.status === 'hidden' && page.published_version_id !== null;

    return (
        <div className="flex items-center justify-end gap-1">
            <Link aria-label={`Edit ${page.path}`} className={iconClass} href={editHref} title="Edit">
                <Pencil aria-hidden className="size-4" />
            </Link>

            {publicHref ? (
                <a
                    aria-label={`Open ${page.path} in a new tab`}
                    className={iconClass}
                    href={publicHref}
                    rel="noreferrer"
                    target="_blank"
                    title="Open in a new tab"
                >
                    <ExternalLink aria-hidden className="size-4" />
                </a>
            ) : (
                <span
                    aria-disabled="true"
                    aria-label="Publish the page to open it"
                    className={`${iconClass} cursor-not-allowed opacity-40 hover:bg-transparent`}
                    title="Publish the page first"
                >
                    <ExternalLink aria-hidden className="size-4" />
                </span>
            )}

            {canHide ? (
                <Form action={`/sites/${siteID}/pages/${page.id}/hide`} method="post">
                    {({ processing }) => (
                        <Button
                            isDisabled={processing}
                            isIconOnly
                            aria-label={`Hide ${page.path}`}
                            className="text-muted"
                            size="sm"
                            type="submit"
                            variant="ghost"
                        >
                            <EyeOff aria-hidden className="size-4" />
                        </Button>
                    )}
                </Form>
            ) : canShow ? (
                <Form action={`/sites/${siteID}/pages/${page.id}/publish`} method="post">
                    {({ processing }) => (
                        <>
                            <input name="version_id" type="hidden" value={page.published_version_id ?? ''} />
                            <Button
                                isDisabled={processing}
                                isIconOnly
                                aria-label={`Show ${page.path}`}
                                className="text-muted"
                                size="sm"
                                type="submit"
                                variant="ghost"
                            >
                                <Eye aria-hidden className="size-4" />
                            </Button>
                        </>
                    )}
                </Form>
            ) : (
                <Button
                    isDisabled
                    isIconOnly
                    aria-label="Publish or hide the page first"
                    className="text-muted"
                    size="sm"
                    variant="ghost"
                >
                    <Eye aria-hidden className="size-4" />
                </Button>
            )}

            <DeletePageButton iconOnly page={page} siteID={siteID} />
        </div>
    );
}
