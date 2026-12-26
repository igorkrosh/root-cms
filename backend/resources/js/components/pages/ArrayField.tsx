import { Button, Input, Label, Modal, Table, TextArea, TextField } from '@heroui/react';
import { ArrowDown, ArrowUp, Pencil, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';

import FileField from '@/components/pages/FileField';
import FormError from '@/components/FormError';
import SelectField from '@/components/variables/SelectField';
import type { ArrayItem, PageTypeVariable, StoredFile } from '@/shared/types';

/** Shows an array variable as a table and edits one item in a modal. */
export default function ArrayField({
    siteID,
    variable,
    label = variable.label,
    value,
    files,
    isDisabled,
    errors,
    path,
    onChange,
}: {
    siteID: string;
    variable: PageTypeVariable;
    label?: string;
    value: ArrayItem[];
    files: StoredFile[];
    isDisabled: boolean;
    errors: Record<string, string | undefined>;
    path: string;
    onChange: (value: ArrayItem[]) => void;
}) {
    const fields = variable.settings?.fields ?? [];
    const maxItems = variable.settings?.maxItems ?? 100;
    const [editing, setEditing] = useState<{ index: number | null; item: ArrayItem } | null>(null);
    const [addedFiles, setAddedFiles] = useState<StoredFile[]>([]);
    const allFiles = [...files, ...addedFiles.filter((file) => !files.some((known) => known.id === file.id))];

    function emptyItem(): ArrayItem {
        const item: ArrayItem = {};
        for (const field of fields) {
            item[field.key] = field.default;
        }

        return item;
    }

    function move(index: number, delta: number) {
        const target = index + delta;
        if (target < 0 || target >= value.length) {
            return;
        }
        const next = [...value];
        [next[index], next[target]] = [next[target], next[index]];
        onChange(next);
    }

    function remove(index: number) {
        onChange(value.filter((_, position) => position !== index));
    }

    function saveItem() {
        if (!editing) {
            return;
        }
        const next = [...value];
        if (editing.index === null) {
            next.push(editing.item);
        } else {
            next[editing.index] = editing.item;
        }
        onChange(next);
        setEditing(null);
    }

    function updateEditing(key: string, fieldValue: string) {
        setEditing((current) => current && { ...current, item: { ...current.item, [key]: fieldValue } });
    }

    function addUploaded(file: StoredFile) {
        setAddedFiles((known) => (known.some((item) => item.id === file.id) ? known : [...known, file]));
    }

    return (
        <div className="flex flex-col gap-3">
            <Label>{label}</Label>
            {value.length === 0 ? (
                <p className="text-sm text-muted">No items yet.</p>
            ) : (
                <Table>
                    <Table.ScrollContainer>
                        <Table.Content aria-label={`${label} items`} className="min-w-[560px]">
                            <Table.Header>
                                <Table.Column className="w-[48px]">#</Table.Column>
                                {fields.map((field) => (
                                    <Table.Column key={field.key}>{field.label}</Table.Column>
                                ))}
                                <Table.Column className="w-[160px]">
                                    <span className="sr-only">Actions</span>
                                </Table.Column>
                            </Table.Header>
                            <Table.Body>
                                {value.map((item, index) => (
                                    <Table.Row key={index}>
                                        <Table.Cell className="w-[48px]">
                                            <span className="text-sm text-muted">{index + 1}</span>
                                        </Table.Cell>
                                        {fields.map((field) => {
                                            const fieldValue = item[field.key] ?? field.default;
                                            const fieldPath = `${path}.${index}.${field.key}`;
                                            if (field.type === 'image' || field.type === 'file') {
                                                return (
                                                    <Table.Cell key={field.key}>
                                                        <FileTableCell
                                                            file={
                                                                allFiles.find((known) => known.id === fieldValue) ??
                                                                null
                                                            }
                                                            value={fieldValue}
                                                        />
                                                        <FormError>{errors[fieldPath]}</FormError>
                                                    </Table.Cell>
                                                );
                                            }

                                            return (
                                                <Table.Cell key={field.key}>
                                                    <span className="text-sm text-foreground">
                                                        {fieldValue === '' ? '—' : fieldValue}
                                                    </span>
                                                    <FormError>{errors[fieldPath]}</FormError>
                                                </Table.Cell>
                                            );
                                        })}
                                        <Table.Cell className="w-[160px]">
                                            {isDisabled ? null : (
                                                <div className="flex items-center justify-end gap-1">
                                                    <Button
                                                        isIconOnly
                                                        aria-label={`Move item ${index + 1} up`}
                                                        className="text-muted"
                                                        isDisabled={index === 0}
                                                        size="sm"
                                                        type="button"
                                                        variant="ghost"
                                                        onPress={() => move(index, -1)}
                                                    >
                                                        <ArrowUp aria-hidden className="size-4" />
                                                    </Button>
                                                    <Button
                                                        isIconOnly
                                                        aria-label={`Move item ${index + 1} down`}
                                                        className="text-muted"
                                                        isDisabled={index === value.length - 1}
                                                        size="sm"
                                                        type="button"
                                                        variant="ghost"
                                                        onPress={() => move(index, 1)}
                                                    >
                                                        <ArrowDown aria-hidden className="size-4" />
                                                    </Button>
                                                    <Button
                                                        isIconOnly
                                                        aria-label={`Edit item ${index + 1}`}
                                                        className="text-muted"
                                                        size="sm"
                                                        type="button"
                                                        variant="ghost"
                                                        onPress={() => setEditing({ index, item: { ...item } })}
                                                    >
                                                        <Pencil aria-hidden className="size-4" />
                                                    </Button>
                                                    <Button
                                                        isIconOnly
                                                        aria-label={`Remove item ${index + 1}`}
                                                        className="text-danger"
                                                        size="sm"
                                                        type="button"
                                                        variant="ghost"
                                                        onPress={() => remove(index)}
                                                    >
                                                        <Trash2 aria-hidden className="size-4" />
                                                    </Button>
                                                </div>
                                            )}
                                        </Table.Cell>
                                    </Table.Row>
                                ))}
                            </Table.Body>
                        </Table.Content>
                    </Table.ScrollContainer>
                </Table>
            )}
            <FormError>{errors[path]}</FormError>
            {isDisabled ? null : (
                <Button
                    className="w-fit"
                    isDisabled={value.length >= maxItems}
                    size="sm"
                    type="button"
                    variant="secondary"
                    onPress={() => setEditing({ index: null, item: emptyItem() })}
                >
                    <Plus aria-hidden className="size-4" />
                    Add item
                </Button>
            )}

            <Modal.Backdrop
                isOpen={editing !== null}
                onOpenChange={(open) => {
                    if (!open) {
                        setEditing(null);
                    }
                }}
            >
                <Modal.Container>
                    <Modal.Dialog className="max-h-[85vh] w-full max-w-[calc(100vw-2rem)] overflow-hidden sm:max-w-2xl">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>{editing?.index === null ? 'New item' : 'Edit item'}</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                Fill the fields of this {label.toLowerCase()} item.
                            </p>
                        </Modal.Header>
                        <Modal.Body className="overflow-y-auto">
                            <div className="flex flex-col gap-4">
                                {fields.map((field) => {
                                    const fieldValue = editing?.item[field.key] ?? field.default;
                                    if (field.type === 'image' || field.type === 'file') {
                                        return (
                                            <FileField
                                                key={field.key}
                                                extensions={field.settings?.extensions ?? []}
                                                files={allFiles}
                                                isDisabled={false}
                                                kind={field.type}
                                                label={field.label}
                                                siteID={siteID}
                                                value={fieldValue}
                                                onChange={(next) => updateEditing(field.key, next)}
                                                onUploaded={addUploaded}
                                            />
                                        );
                                    }

                                    if (field.type === 'select') {
                                        return (
                                            <SelectField
                                                key={field.key}
                                                label={field.label}
                                                options={field.settings?.options ?? []}
                                                value={fieldValue}
                                                onChange={(next) => updateEditing(field.key, next)}
                                            />
                                        );
                                    }

                                    if (field.type === 'textarea') {
                                        return (
                                            <TextField
                                                key={field.key}
                                                value={fieldValue}
                                                variant="secondary"
                                                onChange={(next) => updateEditing(field.key, next)}
                                            >
                                                <Label>{field.label}</Label>
                                                <TextArea rows={4} placeholder={field.label} />
                                            </TextField>
                                        );
                                    }

                                    return (
                                        <TextField
                                            key={field.key}
                                            value={fieldValue}
                                            variant="secondary"
                                            onChange={(next) => updateEditing(field.key, next)}
                                        >
                                            <Label>{field.label}</Label>
                                            <Input
                                                max={
                                                    field.type === 'number'
                                                        ? (field.settings?.max ?? undefined)
                                                        : undefined
                                                }
                                                min={
                                                    field.type === 'number'
                                                        ? (field.settings?.min ?? undefined)
                                                        : undefined
                                                }
                                                placeholder={field.type === 'number' ? undefined : field.label}
                                                step={
                                                    field.type === 'number' ? (field.settings?.step ?? '1') : undefined
                                                }
                                                type={field.type === 'number' ? 'number' : 'text'}
                                            />
                                        </TextField>
                                    );
                                })}
                                <div className="flex justify-end gap-2">
                                    <Button type="button" variant="secondary" onPress={() => setEditing(null)}>
                                        Cancel
                                    </Button>
                                    <Button type="button" onPress={saveItem}>
                                        Save item
                                    </Button>
                                </div>
                            </div>
                        </Modal.Body>
                    </Modal.Dialog>
                </Modal.Container>
            </Modal.Backdrop>
        </div>
    );
}

/** FileTableCell shows the file's name and format instead of a media preview. */
function FileTableCell({ file, value }: { file: StoredFile | null; value: string }) {
    if (value === '') {
        return <span className="text-sm text-muted">—</span>;
    }
    const name = file ? file.name || file.alt || file.id : value;
    const format = file ? fileFormat(file) : '';

    return (
        <div className="flex min-w-0 flex-col">
            <span className="truncate text-sm text-foreground">{name}</span>
            {format === '' ? null : <span className="text-xs text-muted">{format}</span>}
        </div>
    );
}

/** fileFormat reads the stored file extension and falls back to its MIME type. */
function fileFormat(file: StoredFile): string {
    const urlPath = file.url.split('?')[0] ?? '';
    const name = urlPath.slice(urlPath.lastIndexOf('/') + 1);
    const dot = name.lastIndexOf('.');
    if (dot >= 0 && dot < name.length - 1) {
        return name.slice(dot + 1).toUpperCase();
    }
    const subtype = file.content_type.split('/').pop() ?? '';
    const clean = subtype.split('+')[0] ?? '';

    return clean.toUpperCase();
}
