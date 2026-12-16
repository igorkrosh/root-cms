import { Button, Input, Label, TextField } from '@heroui/react';
import { ImagePlus, Trash2, Upload } from 'lucide-react';
import { useRef, useState } from 'react';

import FormError from '@/components/FormError';
import type { StoredFile } from '@/shared/types';

const imageTypes = 'image/jpeg,image/png,image/gif,image/bmp,image/webp,image/svg+xml';

/** Uploads a file or image for a page version and edits its display name. */
export default function FileField({
    siteID,
    label,
    value,
    files,
    kind,
    extensions,
    isDisabled,
    error,
    onChange,
    onUploaded,
}: {
    siteID: string;
    label: string;
    value: string;
    files: StoredFile[];
    kind: 'image' | 'file';
    extensions?: string[];
    isDisabled: boolean;
    error?: string;
    onChange: (value: string) => void;
    onUploaded?: (file: StoredFile) => void;
}) {
    const fileInput = useRef<HTMLInputElement>(null);
    const [added, setAdded] = useState<StoredFile[]>([]);
    const [names, setNames] = useState<Record<string, string>>({});
    const [draftName, setDraftName] = useState<string | null>(null);
    const [uploading, setUploading] = useState(false);
    const [message, setMessage] = useState<string | null>(null);

    const items = [...files, ...added.filter((item) => !files.some((known) => known.id === item.id))];
    const current = items.find((item) => item.id === value) ?? null;
    const name = current ? (draftName ?? names[current.id] ?? current.name) : '';
    const isImage = kind === 'image';
    const accept = isImage
        ? imageTypes
        : extensions && extensions.length > 0
          ? extensions.map((extension) => `.${extension}`).join(',')
          : undefined;

    async function upload(file: File) {
        setMessage(null);
        setUploading(true);
        const body = new FormData();
        body.append('file', file);
        if (!isImage && file.name !== '') {
            body.append('name', file.name.slice(0, 200));
        }

        try {
            const response = await fetch(`/api/v1/sites/${siteID}/files`, {
                method: 'POST',
                headers: { Accept: 'application/json' },
                body,
            });
            const data = await response.json().catch(() => null);
            if (!response.ok) {
                setMessage(problem(data));

                return;
            }

            setAdded((items) => [...items, data as StoredFile]);
            setDraftName(null);
            onUploaded?.(data as StoredFile);
            onChange((data as StoredFile).id);
        } catch {
            setMessage(isImage ? 'The image could not be uploaded.' : 'The file could not be uploaded.');
        } finally {
            setUploading(false);
        }
    }

    async function rename() {
        if (!current || draftName === null || draftName === (names[current.id] ?? current.name)) {
            setDraftName(null);

            return;
        }

        setMessage(null);
        try {
            const response = await fetch(`/api/v1/sites/${siteID}/files/${current.id}`, {
                method: 'PATCH',
                headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
                body: JSON.stringify({ name: draftName }),
            });
            const data = await response.json().catch(() => null);
            if (!response.ok) {
                setMessage(problem(data));

                return;
            }

            setNames((known) => ({ ...known, [current.id]: (data as StoredFile).name }));
            setDraftName(null);
        } catch {
            setMessage('The name could not be saved.');
        }
    }

    return (
        <div className="flex flex-col gap-2">
            <Label>{label}</Label>
            {current ? (
                isImage ? (
                    <img
                        alt={name || current.id}
                        className="max-h-48 w-fit rounded-lg border border-border object-contain"
                        src={current.url}
                    />
                ) : (
                    <a className="w-fit text-sm font-medium text-foreground underline" download href={current.url}>
                        {name || current.alt || current.url}
                    </a>
                )
            ) : (
                <p className="text-sm text-muted">
                    {value === ''
                        ? isImage
                            ? 'No image yet.'
                            : 'No file yet.'
                        : isImage
                          ? 'The image is no longer available.'
                          : 'The file is no longer available.'}
                </p>
            )}

            <div className="flex flex-wrap items-center gap-2">
                <Button
                    isDisabled={isDisabled || uploading}
                    size="sm"
                    type="button"
                    variant="secondary"
                    onPress={() => fileInput.current?.click()}
                >
                    {isImage ? <ImagePlus aria-hidden className="size-4" /> : <Upload aria-hidden className="size-4" />}
                    {uploading
                        ? 'Uploading…'
                        : isImage
                          ? current
                              ? 'Replace image'
                              : 'Upload image'
                          : current
                            ? 'Replace file'
                            : 'Upload file'}
                </Button>
                {current ? (
                    <Button
                        isDisabled={isDisabled}
                        size="sm"
                        type="button"
                        variant="ghost"
                        onPress={() => {
                            setDraftName(null);
                            onChange('');
                        }}
                    >
                        <Trash2 aria-hidden className="size-4" />
                        Remove
                    </Button>
                ) : null}
                <input
                    ref={fileInput}
                    accept={accept}
                    className="hidden"
                    type="file"
                    onChange={(event) => {
                        const file = event.target.files?.[0];
                        event.target.value = '';
                        if (file) {
                            void upload(file);
                        }
                    }}
                />
            </div>

            {current ? (
                <TextField isDisabled={isDisabled} value={name} variant="secondary" onChange={setDraftName}>
                    <Label>{isImage ? 'Name (alt text)' : 'Name'}</Label>
                    <Input
                        placeholder={current.id}
                        onBlur={() => {
                            void rename();
                        }}
                    />
                </TextField>
            ) : null}

            <FormError>{message ?? error}</FormError>
        </div>
    );
}

/** problem reads the first validation message of an API error. */
function problem(data: unknown): string {
    if (data && typeof data === 'object') {
        const body = data as { message?: string; problems?: { message?: string }[] };
        if (body.problems && body.problems.length > 0 && body.problems[0].message) {
            return body.problems[0].message;
        }
        if (body.message) {
            return body.message;
        }
    }

    return 'The file could not be saved.';
}
