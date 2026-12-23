import { Button, Tooltip, toast } from '@heroui/react';
import { Eye } from 'lucide-react';
import { useState } from 'react';

interface PreviewResponse {
    url?: string;
}

/** Opens a signed preview of one saved version on the site host. */
export default function PreviewVersionButton({
    siteID,
    pageID,
    versionID,
    iconOnly = true,
    isDisabled = false,
}: {
    siteID: string;
    pageID: string;
    versionID: string;
    iconOnly?: boolean;
    isDisabled?: boolean;
}) {
    const [processing, setProcessing] = useState(false);

    async function openPreview() {
        if (processing || isDisabled) {
            return;
        }

        // Open the tab synchronously so the browser does not treat the
        // navigation after the API answer as a popup.
        const tab = window.open('about:blank', '_blank');
        setProcessing(true);

        try {
            const response = await fetch(`/api/v1/sites/${siteID}/pages/${pageID}/preview`, {
                method: 'POST',
                credentials: 'same-origin',
                headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
                body: JSON.stringify({ version_id: versionID }),
            });
            if (!response.ok) {
                throw new Error(`preview answered ${response.status}`);
            }

            const data = (await response.json()) as PreviewResponse;
            if (!data.url) {
                throw new Error('preview link is missing');
            }

            if (tab) {
                tab.opener = null;
                tab.location.href = data.url;
            } else {
                window.location.href = data.url;
            }
        } catch {
            tab?.close();
            toast.warning('Could not create a preview link.');
        } finally {
            setProcessing(false);
        }
    }

    if (iconOnly) {
        return (
            <Tooltip delay={0}>
                <Button
                    isIconOnly
                    aria-label="Preview version"
                    className="text-muted"
                    isDisabled={processing || isDisabled}
                    size="sm"
                    type="button"
                    variant="ghost"
                    onPress={openPreview}
                >
                    <Eye aria-hidden className="size-4" />
                </Button>
                <Tooltip.Content>Preview version</Tooltip.Content>
            </Tooltip>
        );
    }

    return (
        <Button isDisabled={processing || isDisabled} type="button" variant="secondary" onPress={openPreview}>
            <Eye aria-hidden className="size-4" />
            {processing ? 'Opening…' : 'Preview version'}
        </Button>
    );
}
