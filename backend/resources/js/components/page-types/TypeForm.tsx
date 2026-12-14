import { Button, Card, Input, Label, ListBox, Modal, Select, Table, TextField } from '@heroui/react';
import { ArrowDown, ArrowUp, Pencil, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import type { InertiaFormProps } from '@inertiajs/react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import type { List, PageTypeLayout, PageTypeVariable } from '@/shared/types';

export interface TypeFormData {
    name: string;
    versionName: string;
    comment: string;
    layout: string;
    variables: PageTypeVariable[];
    revision: number;
}

interface Draft {
    index: number | null;
    key: string;
    label: string;
    type: 'text' | 'number' | 'image' | 'file';
    decimal: boolean;
    min: string;
    max: string;
    step: string;
    extensions: string;
    defaultValue: string;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

const keyPattern = /^[a-z][a-z0-9_]*$/;

/** The editor fields of a page type: its settings and its ordered fields. */
export default function TypeForm({
    form,
    layouts,
    updatedAt,
    canManage,
    canRename,
    onSubmit,
}: {
    form: InertiaFormProps<TypeFormData>;
    layouts: List<PageTypeLayout>;
    updatedAt: string;
    canManage: boolean;
    canRename: boolean;
    onSubmit: (event: FormEvent<HTMLFormElement>) => void;
}) {
    const [draft, setDraft] = useState<Draft | null>(null);
    const [draftError, setDraftError] = useState<string | null>(null);

    function move(index: number, delta: number) {
        const target = index + delta;
        const next = [...form.data.variables];
        if (target < 0 || target >= next.length) {
            return;
        }
        [next[index], next[target]] = [next[target], next[index]];
        form.setData('variables', next);
    }

    function remove(index: number) {
        form.setData(
            'variables',
            form.data.variables.filter((_, position) => position !== index),
        );
    }

    function openDraft(index: number | null) {
        const variable = index === null ? null : form.data.variables[index];
        const settings = variable?.settings ?? null;
        const step = settings?.step ?? null;

        setDraftError(null);
        setDraft({
            index,
            key: variable?.key ?? '',
            label: variable?.label ?? '',
            type: variable?.type ?? 'text',
            decimal: step !== null && Number(step) !== 1,
            min: settings?.min ?? '',
            max: settings?.max ?? '',
            step: step !== null && Number(step) !== 1 ? step : '0.1',
            extensions: (settings?.extensions ?? []).join(', '),
            defaultValue: variable?.default ?? '',
        });
    }

    function confirmDraft() {
        if (!draft) {
            return;
        }

        const key = draft.key.trim();
        const label = draft.label.trim();
        if (!keyPattern.test(key)) {
            setDraftError('The key starts with a letter and uses a-z, 0-9 or _.');
            return;
        }
        if (label === '') {
            setDraftError('The label is required.');
            return;
        }
        if (form.data.variables.some((item, position) => item.key === key && position !== draft.index)) {
            setDraftError('Variable keys must be unique.');
            return;
        }

        const next = [...form.data.variables];
        let settings: PageTypeVariable['settings'] = null;
        if (draft.type === 'number') {
            const min = draft.min.trim();
            const max = draft.max.trim();
            settings = {
                min: min === '' ? null : min,
                max: max === '' ? null : max,
                step: draft.decimal ? draft.step.trim() || '0.1' : '1',
            };
        }
        if (draft.type === 'file') {
            const extensions = draft.extensions
                .split(',')
                .map((extension) => extension.trim().toLowerCase().replace(/^\./, ''))
                .filter((extension) => extension !== '');
            if (extensions.some((extension) => !/^[a-z0-9]+$/.test(extension))) {
                setDraftError('File extensions use a-z and 0-9.');
                return;
            }
            settings = {
                min: null,
                max: null,
                step: null,
                extensions: [...new Set(extensions)],
            };
        }
        const variable: PageTypeVariable = {
            key,
            label,
            type: draft.type,
            default: draft.type === 'image' || draft.type === 'file' ? '' : draft.defaultValue,
            settings,
        };
        if (draft.index === null) {
            next.push(variable);
        } else {
            next[draft.index] = variable;
        }
        form.setData('variables', next);
        setDraft(null);
    }

    return (
        <form className="flex flex-col gap-6" onSubmit={onSubmit}>
            <FormError>{form.errors.revision}</FormError>

            <Card>
                <Card.Header>
                    <Card.Title>Settings</Card.Title>
                    <Card.Description>
                        The name editors see and the layout the pages of this type render through.
                    </Card.Description>
                </Card.Header>
                <Card.Content className="grid gap-4 sm:grid-cols-2">
                    <TextField
                        isDisabled={!canManage || !canRename}
                        isRequired
                        value={form.data.name}
                        variant="secondary"
                        onChange={(name) => form.setData('name', name)}
                    >
                        <Label>Type name</Label>
                        <Input placeholder="News" />
                        {canRename ? <FormError>{form.errors.name}</FormError> : null}
                        {canRename ? null : (
                            <p className="text-xs text-muted">The type name is edited on the active version.</p>
                        )}
                    </TextField>

                    <div>
                        <Select
                            isDisabled={!canManage}
                            value={form.data.layout}
                            variant="secondary"
                            onChange={(layout) => form.setData('layout', String(layout ?? form.data.layout))}
                        >
                            <Label>Layout</Label>
                            <Select.Trigger>
                                <Select.Value />
                                <Select.Indicator />
                            </Select.Trigger>
                            <Select.Popover>
                                <ListBox>
                                    {layouts.items.map((layout) => (
                                        <ListBox.Item key={layout.name} id={layout.name} textValue={layout.title}>
                                            {layout.title}
                                            <ListBox.ItemIndicator />
                                        </ListBox.Item>
                                    ))}
                                </ListBox>
                            </Select.Popover>
                        </Select>
                        <FormError>{form.errors.layout}</FormError>
                    </div>
                </Card.Content>
            </Card>

            <section className="flex flex-col gap-3">
                <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="min-w-0 space-y-1">
                        <h2 className="text-lg font-semibold tracking-tight">Variables</h2>
                        <p className="text-sm text-muted">Pages of this type ask for these fields, top to bottom.</p>
                    </div>
                    {canManage ? (
                        <Button size="sm" type="button" variant="secondary" onPress={() => openDraft(null)}>
                            <Plus aria-hidden className="size-4" />
                            Add variable
                        </Button>
                    ) : null}
                </div>

                {form.data.variables.length === 0 ? (
                    <p className="text-sm text-muted">No variables yet. The page renders without content fields.</p>
                ) : (
                    <Table>
                        <Table.ScrollContainer>
                            <Table.Content aria-label="Variables" className="min-w-[860px]">
                                <Table.Header>
                                    <Table.Column isRowHeader>Name</Table.Column>
                                    <Table.Column className="w-[180px]">Key</Table.Column>
                                    <Table.Column className="w-[120px]">Type</Table.Column>
                                    <Table.Column className="w-[180px]">Updated</Table.Column>
                                    <Table.Column className="w-[200px]">
                                        <span className="sr-only">Actions</span>
                                    </Table.Column>
                                </Table.Header>
                                <Table.Body>
                                    {form.data.variables.map((variable, index) => (
                                        <Table.Row key={`${variable.key}-${index}`}>
                                            <Table.Cell>
                                                <div className="font-medium text-foreground">{variable.label}</div>
                                                <FormError>{form.errors[`variables.${index}.label`]}</FormError>
                                            </Table.Cell>
                                            <Table.Cell className="w-[180px]">
                                                <code className="text-sm text-muted">{variable.key}</code>
                                                <FormError>{form.errors[`variables.${index}.key`]}</FormError>
                                            </Table.Cell>
                                            <Table.Cell className="w-[120px]">
                                                <span className="text-sm text-muted">
                                                    {variable.type === 'number'
                                                        ? 'Number'
                                                        : variable.type === 'image'
                                                          ? 'Image'
                                                          : variable.type === 'file'
                                                            ? 'File'
                                                            : 'Text'}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[180px]">
                                                <span className="whitespace-nowrap text-sm text-muted">
                                                    {dateFormat.format(new Date(updatedAt))}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell className="w-[200px]">
                                                {canManage ? (
                                                    <div className="flex items-center justify-end gap-1">
                                                        <Button
                                                            isIconOnly
                                                            aria-label={`Move ${variable.label} up`}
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
                                                            aria-label={`Move ${variable.label} down`}
                                                            className="text-muted"
                                                            isDisabled={index === form.data.variables.length - 1}
                                                            size="sm"
                                                            type="button"
                                                            variant="ghost"
                                                            onPress={() => move(index, 1)}
                                                        >
                                                            <ArrowDown aria-hidden className="size-4" />
                                                        </Button>
                                                        <Button
                                                            isIconOnly
                                                            aria-label={`Edit ${variable.label}`}
                                                            className="text-muted"
                                                            size="sm"
                                                            type="button"
                                                            variant="ghost"
                                                            onPress={() => openDraft(index)}
                                                        >
                                                            <Pencil aria-hidden className="size-4" />
                                                        </Button>
                                                        <Button
                                                            isIconOnly
                                                            aria-label={`Delete ${variable.label}`}
                                                            className="text-danger"
                                                            size="sm"
                                                            type="button"
                                                            variant="ghost"
                                                            onPress={() => remove(index)}
                                                        >
                                                            <Trash2 aria-hidden className="size-4" />
                                                        </Button>
                                                    </div>
                                                ) : null}
                                            </Table.Cell>
                                        </Table.Row>
                                    ))}
                                </Table.Body>
                            </Table.Content>
                        </Table.ScrollContainer>
                    </Table>
                )}

                <FormError>{form.errors.variables}</FormError>
            </section>

            <Modal.Backdrop
                isOpen={draft !== null}
                onOpenChange={(open) => {
                    if (!open) {
                        setDraft(null);
                    }
                }}
            >
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>{draft?.index === null ? 'New variable' : 'Edit variable'}</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                The key is what the layout reads; the label is what editors see. A version without a
                                value for the key renders the default.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <div className="flex flex-col gap-4">
                                <Select
                                    value={draft?.type ?? 'text'}
                                    variant="secondary"
                                    onChange={(type) =>
                                        setDraft(
                                            (current) =>
                                                current && {
                                                    ...current,
                                                    type:
                                                        type === 'number'
                                                            ? 'number'
                                                            : type === 'image'
                                                              ? 'image'
                                                              : type === 'file'
                                                                ? 'file'
                                                                : 'text',
                                                },
                                        )
                                    }
                                >
                                    <Label>Type</Label>
                                    <Select.Trigger>
                                        <Select.Value />
                                        <Select.Indicator />
                                    </Select.Trigger>
                                    <Select.Popover>
                                        <ListBox>
                                            <ListBox.Item id="text" textValue="Text">
                                                Text
                                                <ListBox.ItemIndicator />
                                            </ListBox.Item>
                                            <ListBox.Item id="number" textValue="Number">
                                                Number
                                                <ListBox.ItemIndicator />
                                            </ListBox.Item>
                                            <ListBox.Item id="image" textValue="Image">
                                                Image
                                                <ListBox.ItemIndicator />
                                            </ListBox.Item>
                                            <ListBox.Item id="file" textValue="File">
                                                File
                                                <ListBox.ItemIndicator />
                                            </ListBox.Item>
                                        </ListBox>
                                    </Select.Popover>
                                </Select>
                                <TextField
                                    isRequired
                                    value={draft?.key ?? ''}
                                    variant="secondary"
                                    onChange={(key) => setDraft((current) => current && { ...current, key })}
                                >
                                    <Label>Key</Label>
                                    <Input autoFocus placeholder="lead" />
                                </TextField>
                                <TextField
                                    isRequired
                                    value={draft?.label ?? ''}
                                    variant="secondary"
                                    onChange={(label) => setDraft((current) => current && { ...current, label })}
                                >
                                    <Label>Label</Label>
                                    <Input placeholder="Lead" />
                                </TextField>

                                {draft?.type === 'number' ? (
                                    <>
                                        <Select
                                            value={draft.decimal ? 'decimal' : 'integer'}
                                            variant="secondary"
                                            onChange={(mode) =>
                                                setDraft(
                                                    (current) => current && { ...current, decimal: mode === 'decimal' },
                                                )
                                            }
                                        >
                                            <Label>Numbers</Label>
                                            <Select.Trigger>
                                                <Select.Value />
                                                <Select.Indicator />
                                            </Select.Trigger>
                                            <Select.Popover>
                                                <ListBox>
                                                    <ListBox.Item id="integer" textValue="Whole numbers">
                                                        Whole numbers
                                                        <ListBox.ItemIndicator />
                                                    </ListBox.Item>
                                                    <ListBox.Item id="decimal" textValue="Decimals">
                                                        Decimals
                                                        <ListBox.ItemIndicator />
                                                    </ListBox.Item>
                                                </ListBox>
                                            </Select.Popover>
                                        </Select>
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <TextField
                                                value={draft.min}
                                                variant="secondary"
                                                onChange={(min) =>
                                                    setDraft((current) => current && { ...current, min })
                                                }
                                            >
                                                <Label>Minimum</Label>
                                                <Input placeholder="Optional" step="any" type="number" />
                                            </TextField>
                                            <TextField
                                                value={draft.max}
                                                variant="secondary"
                                                onChange={(max) =>
                                                    setDraft((current) => current && { ...current, max })
                                                }
                                            >
                                                <Label>Maximum</Label>
                                                <Input placeholder="Optional" step="any" type="number" />
                                            </TextField>
                                        </div>
                                        {draft.decimal ? (
                                            <TextField
                                                value={draft.step}
                                                variant="secondary"
                                                onChange={(step) =>
                                                    setDraft((current) => current && { ...current, step })
                                                }
                                            >
                                                <Label>Step</Label>
                                                <Input placeholder="0.1" step="any" type="number" />
                                            </TextField>
                                        ) : null}
                                    </>
                                ) : null}

                                {draft?.type === 'file' ? (
                                    <TextField
                                        value={draft.extensions}
                                        variant="secondary"
                                        onChange={(extensions) =>
                                            setDraft((current) => current && { ...current, extensions })
                                        }
                                    >
                                        <Label>Allowed file types</Label>
                                        <Input placeholder="pdf, docx, zip" />
                                        <p className="text-xs text-muted">
                                            Comma-separated extensions. Leave empty to allow any safe file.
                                        </p>
                                    </TextField>
                                ) : null}

                                {draft?.type === 'image' || draft?.type === 'file' ? null : (
                                    <TextField
                                        value={draft?.defaultValue ?? ''}
                                        variant="secondary"
                                        onChange={(defaultValue) =>
                                            setDraft((current) => current && { ...current, defaultValue })
                                        }
                                    >
                                        <Label>Default value</Label>
                                        <Input
                                            placeholder="Optional"
                                            step="any"
                                            type={draft?.type === 'number' ? 'number' : 'text'}
                                        />
                                    </TextField>
                                )}
                                <FormError>{draftError}</FormError>
                                <div className="flex justify-end gap-2">
                                    <Button type="button" variant="secondary" onPress={() => setDraft(null)}>
                                        Cancel
                                    </Button>
                                    <Button type="button" onPress={confirmDraft}>
                                        Save variable
                                    </Button>
                                </div>
                            </div>
                        </Modal.Body>
                    </Modal.Dialog>
                </Modal.Container>
            </Modal.Backdrop>
        </form>
    );
}
