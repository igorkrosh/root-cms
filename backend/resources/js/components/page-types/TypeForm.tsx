import { Button, Card, Input, Label, ListBox, Modal, Select, Table, TextField } from '@heroui/react';
import { ArrowDown, ArrowUp, Pencil, Plus, Trash2 } from 'lucide-react';
import { Fragment, useState } from 'react';
import type { InertiaFormProps } from '@inertiajs/react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import { groupColor } from '@/shared/groupColors';
import type { GroupColor } from '@/shared/groupColors';
import type { List, PageTypeLayout, PageTypeVariable } from '@/shared/types';

export interface TypeFormData {
    name: string;
    versionName: string;
    comment: string;
    layout: string;
    variables: PageTypeVariable[];
    revision: number;
}

type VariableType = 'text' | 'number' | 'image' | 'file' | 'array';

interface Draft {
    index: number | null;
    key: string;
    label: string;
    type: VariableType;
    decimal: boolean;
    min: string;
    max: string;
    step: string;
    extensions: string;
    defaultValue: string;
    maxItems: string;
    fields: PageTypeVariable[];
    group: string;
}

interface VariableBlock {
    group: string;
    start: number;
    length: number;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

const keyPattern = /^[a-z][a-z0-9_]*$/;

function variableBlocks(variables: PageTypeVariable[]): VariableBlock[] {
    const blocks: VariableBlock[] = [];
    let index = 0;
    while (index < variables.length) {
        const group = variables[index].group;
        if (group === '') {
            blocks.push({ group, start: index, length: 1 });
            index += 1;
            continue;
        }
        let end = index + 1;
        while (end < variables.length && variables[end].group === group) {
            end += 1;
        }
        blocks.push({ group, start: index, length: end - index });
        index = end;
    }

    return blocks;
}

function lastGroupIndex(variables: PageTypeVariable[], group: string): number {
    let last = -1;
    variables.forEach((variable, index) => {
        if (variable.group === group) {
            last = index;
        }
    });

    return last;
}

function typeLabel(type: VariableType): string {
    switch (type) {
        case 'number':
            return 'Number';
        case 'image':
            return 'Image';
        case 'file':
            return 'File';
        case 'array':
            return 'Array';
        default:
            return 'Text';
    }
}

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
    const [fieldDraft, setFieldDraft] = useState<Draft | null>(null);
    const [draftError, setDraftError] = useState<string | null>(null);
    const [renaming, setRenaming] = useState<string | null>(null);
    const [renameValue, setRenameValue] = useState('');
    const [renameError, setRenameError] = useState<string | null>(null);

    const blocks = variableBlocks(form.data.variables);
    const existingGroups = Array.from(
        new Set(form.data.variables.map((variable) => variable.group).filter((group) => group !== '')),
    );
    const groupColors = new Map<string, GroupColor>();
    for (const variable of form.data.variables) {
        if (variable.group !== '' && !groupColors.has(variable.group)) {
            groupColors.set(variable.group, groupColor(variable.group));
        }
    }

    function moveBlock(blockIndex: number, delta: number) {
        const target = blockIndex + delta;
        const current = blocks[blockIndex];
        const other = blocks[target];
        if (!current || !other) {
            return;
        }
        const variables = form.data.variables;
        const [first, second] = current.start < other.start ? [current, other] : [other, current];
        form.setData('variables', [
            ...variables.slice(0, first.start),
            ...variables.slice(second.start, second.start + second.length),
            ...variables.slice(first.start, first.start + first.length),
            ...variables.slice(second.start + second.length),
        ]);
    }

    function moveWithinGroup(index: number, delta: number) {
        const variables = form.data.variables;
        const target = index + delta;
        if (target < 0 || target >= variables.length || variables[target].group !== variables[index].group) {
            return;
        }
        const next = [...variables];
        [next[index], next[target]] = [next[target], next[index]];
        form.setData('variables', next);
    }

    function openRename(group: string) {
        setRenaming(group);
        setRenameValue(group);
        setRenameError(null);
    }

    function confirmRename() {
        if (renaming === null) {
            return;
        }
        const nextName = renameValue.trim();
        if (nextName !== '' && nextName !== renaming && existingGroups.includes(nextName)) {
            setRenameError('A group with this name already exists.');
            return;
        }
        form.setData(
            'variables',
            form.data.variables.map((variable) =>
                variable.group === renaming ? { ...variable, group: nextName } : variable,
            ),
        );
        setRenaming(null);
        setRenameError(null);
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
        setFieldDraft(null);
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
            maxItems: settings?.maxItems != null ? String(settings.maxItems) : '',
            fields: settings?.fields ?? [],
            group: variable?.group ?? '',
        });
    }

    function updateDraft(patch: Partial<Draft>) {
        setDraft((current) => current && { ...current, ...patch });
    }

    function updateFieldDraft(patch: Partial<Draft>) {
        setFieldDraft((current) => current && { ...current, ...patch });
    }

    function scalarSettings(target: Draft): { settings: PageTypeVariable['settings']; error?: string } {
        if (target.type === 'number') {
            const min = target.min.trim();
            const max = target.max.trim();

            return {
                settings: {
                    min: min === '' ? null : min,
                    max: max === '' ? null : max,
                    step: target.decimal ? target.step.trim() || '0.1' : '1',
                },
            };
        }
        if (target.type === 'file') {
            const extensions = target.extensions
                .split(',')
                .map((extension) => extension.trim().toLowerCase().replace(/^\./, ''))
                .filter((extension) => extension !== '');
            if (extensions.some((extension) => !/^[a-z0-9]+$/.test(extension))) {
                return { settings: null, error: 'File extensions use a-z and 0-9.' };
            }

            return {
                settings: {
                    min: null,
                    max: null,
                    step: null,
                    extensions: [...new Set(extensions)],
                },
            };
        }

        return { settings: null };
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
        let defaultValue = draft.defaultValue;
        if (draft.type === 'array') {
            if (draft.fields.length === 0) {
                setDraftError('Add at least one field.');
                return;
            }
            const maxText = draft.maxItems.trim();
            let maxItems: number | null = null;
            if (maxText !== '') {
                const parsed = Number(maxText);
                if (!Number.isInteger(parsed) || parsed < 1 || parsed > 1000) {
                    setDraftError('Maximum items must be a whole number between 1 and 1000.');
                    return;
                }
                maxItems = parsed;
            }
            settings = {
                min: null,
                max: null,
                step: null,
                maxItems,
                fields: draft.fields,
            };
            defaultValue = '';
        } else {
            const built = scalarSettings(draft);
            if (built.error) {
                setDraftError(built.error);
                return;
            }
            settings = built.settings;
            if (draft.type === 'image' || draft.type === 'file') {
                defaultValue = '';
            }
        }

        const group = draft.group.trim();
        const variable: PageTypeVariable = {
            key,
            label,
            type: draft.type,
            default: defaultValue,
            group,
            settings,
        };
        if (draft.index === null) {
            if (group !== '') {
                const last = lastGroupIndex(next, group);
                if (last >= 0) {
                    next.splice(last + 1, 0, variable);
                } else {
                    next.push(variable);
                }
            } else {
                next.push(variable);
            }
        } else if (next[draft.index].group === group) {
            next[draft.index] = variable;
        } else {
            const oldIndex = draft.index;
            next.splice(oldIndex, 1);
            const last = group === '' ? -1 : lastGroupIndex(next, group);
            next.splice(last >= 0 ? last + 1 : Math.min(oldIndex, next.length), 0, variable);
        }
        form.setData('variables', next);
        setDraft(null);
        setFieldDraft(null);
    }

    function openFieldDraft(index: number | null) {
        if (!draft) {
            return;
        }
        const field = index === null ? null : draft.fields[index];
        const settings = field?.settings ?? null;
        const step = settings?.step ?? null;

        setDraftError(null);
        setFieldDraft({
            index,
            key: field?.key ?? '',
            label: field?.label ?? '',
            type: field?.type && field.type !== 'array' ? field.type : 'text',
            decimal: step !== null && Number(step) !== 1,
            min: settings?.min ?? '',
            max: settings?.max ?? '',
            step: step !== null && Number(step) !== 1 ? step : '0.1',
            extensions: (settings?.extensions ?? []).join(', '),
            defaultValue: field?.default ?? '',
            maxItems: '',
            fields: [],
            group: '',
        });
    }

    function confirmFieldDraft() {
        if (!draft || !fieldDraft) {
            return;
        }
        const key = fieldDraft.key.trim();
        const label = fieldDraft.label.trim();
        if (!keyPattern.test(key)) {
            setDraftError('The key starts with a letter and uses a-z, 0-9 or _.');
            return;
        }
        if (label === '') {
            setDraftError('The label is required.');
            return;
        }
        if (draft.fields.some((item, position) => item.key === key && position !== fieldDraft.index)) {
            setDraftError('Field keys must be unique.');
            return;
        }
        const built = scalarSettings(fieldDraft);
        if (built.error) {
            setDraftError(built.error);
            return;
        }
        const field: PageTypeVariable = {
            key,
            label,
            type: fieldDraft.type,
            default: fieldDraft.type === 'image' || fieldDraft.type === 'file' ? '' : fieldDraft.defaultValue,
            group: '',
            settings: built.settings,
        };
        const fields = [...draft.fields];
        if (fieldDraft.index === null) {
            fields.push(field);
        } else {
            fields[fieldDraft.index] = field;
        }
        setDraft({ ...draft, fields });
        setFieldDraft(null);
        setDraftError(null);
    }

    function moveField(index: number, delta: number) {
        if (!draft) {
            return;
        }
        const target = index + delta;
        if (target < 0 || target >= draft.fields.length) {
            return;
        }
        const fields = [...draft.fields];
        [fields[index], fields[target]] = [fields[target], fields[index]];
        setDraft({ ...draft, fields });
    }

    function removeField(index: number) {
        if (!draft) {
            return;
        }
        setDraft({ ...draft, fields: draft.fields.filter((_, position) => position !== index) });
    }

    function scalarControls(target: Draft, update: (patch: Partial<Draft>) => void) {
        return (
            <>
                {target.type === 'number' ? (
                    <>
                        <Select
                            value={target.decimal ? 'decimal' : 'integer'}
                            variant="secondary"
                            onChange={(mode) => update({ decimal: mode === 'decimal' })}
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
                            <TextField value={target.min} variant="secondary" onChange={(min) => update({ min })}>
                                <Label>Minimum</Label>
                                <Input placeholder="Optional" step="any" type="number" />
                            </TextField>
                            <TextField value={target.max} variant="secondary" onChange={(max) => update({ max })}>
                                <Label>Maximum</Label>
                                <Input placeholder="Optional" step="any" type="number" />
                            </TextField>
                        </div>
                        {target.decimal ? (
                            <TextField value={target.step} variant="secondary" onChange={(step) => update({ step })}>
                                <Label>Step</Label>
                                <Input placeholder="0.1" step="any" type="number" />
                            </TextField>
                        ) : null}
                    </>
                ) : null}

                {target.type === 'file' ? (
                    <TextField
                        value={target.extensions}
                        variant="secondary"
                        onChange={(extensions) => update({ extensions })}
                    >
                        <Label>Allowed file types</Label>
                        <Input placeholder="pdf, docx, zip" />
                        <p className="text-xs text-muted">
                            Comma-separated extensions. Leave empty to allow any safe file.
                        </p>
                    </TextField>
                ) : null}

                {target.type === 'image' || target.type === 'file' ? null : (
                    <TextField
                        value={target.defaultValue}
                        variant="secondary"
                        onChange={(defaultValue) => update({ defaultValue })}
                    >
                        <Label>Default value</Label>
                        <Input placeholder="Optional" step="any" type={target.type === 'number' ? 'number' : 'text'} />
                    </TextField>
                )}
            </>
        );
    }

    function renderVariableRow(
        variable: PageTypeVariable,
        index: number,
        grouped: boolean,
        upDisabled: boolean,
        downDisabled: boolean,
        onUp: () => void,
        onDown: () => void,
    ) {
        const trailing = grouped ? ' border-b-0' : '';

        return (
            <Table.Row key={`${variable.key}-${index}`} className={grouped ? 'border-b-0' : undefined}>
                <Table.Cell className={grouped ? 'pl-8 border-b-0' : undefined}>
                    <div className="font-medium text-foreground">{variable.label}</div>
                    <FormError>{form.errors[`variables.${index}.label`]}</FormError>
                </Table.Cell>
                <Table.Cell className={`w-[180px]${trailing}`}>
                    <code className="text-sm text-muted">{variable.key}</code>
                    <FormError>{form.errors[`variables.${index}.key`]}</FormError>
                </Table.Cell>
                <Table.Cell className={`w-[140px]${trailing}`}>
                    <span className="text-sm text-muted">
                        {variable.type === 'array'
                            ? `Array · ${variable.settings?.fields?.length ?? 0} fields`
                            : typeLabel(variable.type)}
                    </span>
                </Table.Cell>
                <Table.Cell className={`w-[180px]${trailing}`}>
                    <span className="whitespace-nowrap text-sm text-muted">
                        {dateFormat.format(new Date(updatedAt))}
                    </span>
                </Table.Cell>
                <Table.Cell className={`w-[200px]${trailing}`}>
                    {canManage ? (
                        <div className="flex items-center justify-end gap-1">
                            <Button
                                isIconOnly
                                aria-label={`Move ${variable.label} up`}
                                className="text-muted"
                                isDisabled={upDisabled}
                                size="sm"
                                type="button"
                                variant="ghost"
                                onPress={onUp}
                            >
                                <ArrowUp aria-hidden className="size-4" />
                            </Button>
                            <Button
                                isIconOnly
                                aria-label={`Move ${variable.label} down`}
                                className="text-muted"
                                isDisabled={downDisabled}
                                size="sm"
                                type="button"
                                variant="ghost"
                                onPress={onDown}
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
        );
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
                                    <Table.Column className="w-[140px]">Type</Table.Column>
                                    <Table.Column className="w-[180px]">Updated</Table.Column>
                                    <Table.Column className="w-[200px]">
                                        <span className="sr-only">Actions</span>
                                    </Table.Column>
                                </Table.Header>
                                <Table.Body>
                                    {blocks.map((block, blockIndex) => {
                                        const color = block.group === '' ? undefined : groupColors.get(block.group);
                                        if (block.group === '') {
                                            const variable = form.data.variables[block.start];
                                            return renderVariableRow(
                                                variable,
                                                block.start,
                                                false,
                                                blockIndex === 0,
                                                blockIndex === blocks.length - 1,
                                                () => moveBlock(blockIndex, -1),
                                                () => moveBlock(blockIndex, 1),
                                            );
                                        }

                                        return (
                                            <Fragment key={`${block.group}-${block.start}`}>
                                                <Table.Row className="border-b-0">
                                                    <Table.Cell
                                                        className={`border-b-0 ${color?.headerRow ?? ''}`}
                                                        colSpan={5}
                                                    >
                                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                                            <span className="text-sm font-semibold text-foreground">
                                                                {block.group}
                                                            </span>
                                                            {canManage ? (
                                                                <div className="flex items-center gap-1">
                                                                    <Button
                                                                        isIconOnly
                                                                        aria-label={`Rename group ${block.group}`}
                                                                        className="text-muted"
                                                                        size="sm"
                                                                        type="button"
                                                                        variant="ghost"
                                                                        onPress={() => openRename(block.group)}
                                                                    >
                                                                        <Pencil aria-hidden className="size-4" />
                                                                    </Button>
                                                                    <Button
                                                                        isIconOnly
                                                                        aria-label={`Move group ${block.group} up`}
                                                                        className="text-muted"
                                                                        isDisabled={blockIndex === 0}
                                                                        size="sm"
                                                                        type="button"
                                                                        variant="ghost"
                                                                        onPress={() => moveBlock(blockIndex, -1)}
                                                                    >
                                                                        <ArrowUp aria-hidden className="size-4" />
                                                                    </Button>
                                                                    <Button
                                                                        isIconOnly
                                                                        aria-label={`Move group ${block.group} down`}
                                                                        className="text-muted"
                                                                        isDisabled={blockIndex === blocks.length - 1}
                                                                        size="sm"
                                                                        type="button"
                                                                        variant="ghost"
                                                                        onPress={() => moveBlock(blockIndex, 1)}
                                                                    >
                                                                        <ArrowDown aria-hidden className="size-4" />
                                                                    </Button>
                                                                </div>
                                                            ) : null}
                                                        </div>
                                                    </Table.Cell>
                                                </Table.Row>
                                                {form.data.variables
                                                    .slice(block.start, block.start + block.length)
                                                    .map((variable, offset) => {
                                                        const index = block.start + offset;
                                                        return renderVariableRow(
                                                            variable,
                                                            index,
                                                            true,
                                                            offset === 0,
                                                            offset === block.length - 1,
                                                            () => moveWithinGroup(index, -1),
                                                            () => moveWithinGroup(index, 1),
                                                        );
                                                    })}
                                            </Fragment>
                                        );
                                    })}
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
                        setFieldDraft(null);
                        setDraftError(null);
                    }
                }}
            >
                <Modal.Container>
                    <Modal.Dialog className="max-h-[85vh] w-full max-w-[calc(100vw-2rem)] overflow-hidden sm:max-w-2xl">
                        <Modal.CloseTrigger />
                        {fieldDraft ? (
                            <>
                                <Modal.Header>
                                    <Modal.Heading>
                                        {fieldDraft.index === null ? 'New item field' : 'Edit item field'}
                                    </Modal.Heading>
                                    <p className="mt-1.5 text-sm text-muted">
                                        Every item of the array carries these fields in order.
                                    </p>
                                </Modal.Header>
                                <Modal.Body className="overflow-y-auto">
                                    <div className="flex flex-col gap-4">
                                        <Select
                                            value={fieldDraft.type}
                                            variant="secondary"
                                            onChange={(type) =>
                                                updateFieldDraft({
                                                    type:
                                                        type === 'number'
                                                            ? 'number'
                                                            : type === 'image'
                                                              ? 'image'
                                                              : type === 'file'
                                                                ? 'file'
                                                                : 'text',
                                                })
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
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <TextField
                                                isRequired
                                                value={fieldDraft.key}
                                                variant="secondary"
                                                onChange={(key) => updateFieldDraft({ key })}
                                            >
                                                <Label>Key</Label>
                                                <Input autoFocus placeholder="image" />
                                            </TextField>
                                            <TextField
                                                isRequired
                                                value={fieldDraft.label}
                                                variant="secondary"
                                                onChange={(label) => updateFieldDraft({ label })}
                                            >
                                                <Label>Label</Label>
                                                <Input placeholder="Image" />
                                            </TextField>
                                        </div>
                                        {scalarControls(fieldDraft, updateFieldDraft)}
                                        <FormError>{draftError}</FormError>
                                        <div className="flex justify-end gap-2">
                                            <Button
                                                type="button"
                                                variant="secondary"
                                                onPress={() => {
                                                    setFieldDraft(null);
                                                    setDraftError(null);
                                                }}
                                            >
                                                Back
                                            </Button>
                                            <Button type="button" onPress={confirmFieldDraft}>
                                                Save field
                                            </Button>
                                        </div>
                                    </div>
                                </Modal.Body>
                            </>
                        ) : (
                            <>
                                <Modal.Header>
                                    <Modal.Heading>
                                        {draft?.index === null ? 'New variable' : 'Edit variable'}
                                    </Modal.Heading>
                                    <p className="mt-1.5 text-sm text-muted">
                                        The key is what the layout reads; the label is what editors see. A version
                                        without a value for the key renders the default.
                                    </p>
                                </Modal.Header>
                                <Modal.Body className="overflow-y-auto">
                                    <div className="flex flex-col gap-4">
                                        <div
                                            className={
                                                draft?.type === 'array' ? 'grid gap-4 sm:grid-cols-2' : undefined
                                            }
                                        >
                                            <Select
                                                value={draft?.type ?? 'text'}
                                                variant="secondary"
                                                onChange={(type) =>
                                                    updateDraft({
                                                        type:
                                                            type === 'number'
                                                                ? 'number'
                                                                : type === 'image'
                                                                  ? 'image'
                                                                  : type === 'file'
                                                                    ? 'file'
                                                                    : type === 'array'
                                                                      ? 'array'
                                                                      : 'text',
                                                    })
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
                                                        <ListBox.Item id="array" textValue="Array">
                                                            Array
                                                            <ListBox.ItemIndicator />
                                                        </ListBox.Item>
                                                    </ListBox>
                                                </Select.Popover>
                                            </Select>
                                            {draft?.type === 'array' ? (
                                                <TextField
                                                    value={draft.maxItems}
                                                    variant="secondary"
                                                    onChange={(maxItems) => updateDraft({ maxItems })}
                                                >
                                                    <Label>Maximum items</Label>
                                                    <Input placeholder="100" step="1" type="number" />
                                                </TextField>
                                            ) : null}
                                        </div>
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <TextField
                                                isRequired
                                                value={draft?.key ?? ''}
                                                variant="secondary"
                                                onChange={(key) => updateDraft({ key })}
                                            >
                                                <Label>Key</Label>
                                                <Input autoFocus placeholder="lead" />
                                            </TextField>
                                            <TextField
                                                isRequired
                                                value={draft?.label ?? ''}
                                                variant="secondary"
                                                onChange={(label) => updateDraft({ label })}
                                            >
                                                <Label>Label</Label>
                                                <Input placeholder="Lead" />
                                            </TextField>
                                        </div>

                                        <div className="flex flex-col gap-2">
                                            <TextField
                                                value={draft?.group ?? ''}
                                                variant="secondary"
                                                onChange={(group) => updateDraft({ group })}
                                            >
                                                <Label>Group</Label>
                                                <Input placeholder="Optional, e.g. Slider" />
                                                <p className="text-xs text-muted">
                                                    Variables in the same group stay together and move as one block.
                                                </p>
                                            </TextField>
                                            {existingGroups.length > 0 ? (
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <span className="text-xs text-muted">Existing groups:</span>
                                                    {existingGroups.map((group) => (
                                                        <Button
                                                            key={group}
                                                            size="sm"
                                                            type="button"
                                                            variant={
                                                                draft?.group.trim() === group ? 'primary' : 'secondary'
                                                            }
                                                            onPress={() => updateDraft({ group })}
                                                        >
                                                            {group}
                                                        </Button>
                                                    ))}
                                                </div>
                                            ) : null}
                                        </div>

                                        {draft?.type === 'array' ? (
                                            <>
                                                <div className="flex flex-col gap-2">
                                                    <div className="flex items-center justify-between gap-2">
                                                        <Label>Item fields</Label>
                                                        <Button
                                                            size="sm"
                                                            type="button"
                                                            variant="secondary"
                                                            onPress={() => openFieldDraft(null)}
                                                        >
                                                            <Plus aria-hidden className="size-4" />
                                                            Add field
                                                        </Button>
                                                    </div>
                                                    {draft.fields.length === 0 ? (
                                                        <p className="text-sm text-muted">
                                                            Add at least one field for each item.
                                                        </p>
                                                    ) : (
                                                        <Table>
                                                            <Table.ScrollContainer>
                                                                <Table.Content
                                                                    aria-label="Item fields"
                                                                    className="min-w-[520px]"
                                                                >
                                                                    <Table.Header>
                                                                        <Table.Column isRowHeader>Name</Table.Column>
                                                                        <Table.Column className="w-[160px]">
                                                                            Key
                                                                        </Table.Column>
                                                                        <Table.Column className="w-[110px]">
                                                                            Type
                                                                        </Table.Column>
                                                                        <Table.Column className="w-[160px]">
                                                                            <span className="sr-only">Actions</span>
                                                                        </Table.Column>
                                                                    </Table.Header>
                                                                    <Table.Body>
                                                                        {draft.fields.map((field, index) => (
                                                                            <Table.Row key={`${field.key}-${index}`}>
                                                                                <Table.Cell>
                                                                                    <div className="truncate font-medium text-foreground">
                                                                                        {field.label}
                                                                                    </div>
                                                                                </Table.Cell>
                                                                                <Table.Cell className="w-[160px]">
                                                                                    <code className="text-sm text-muted">
                                                                                        {field.key}
                                                                                    </code>
                                                                                </Table.Cell>
                                                                                <Table.Cell className="w-[110px]">
                                                                                    <span className="text-sm text-muted">
                                                                                        {typeLabel(field.type)}
                                                                                    </span>
                                                                                </Table.Cell>
                                                                                <Table.Cell className="w-[160px]">
                                                                                    <div className="flex items-center justify-end gap-1">
                                                                                        <Button
                                                                                            isIconOnly
                                                                                            aria-label={`Move ${field.label} up`}
                                                                                            className="text-muted"
                                                                                            isDisabled={index === 0}
                                                                                            size="sm"
                                                                                            type="button"
                                                                                            variant="ghost"
                                                                                            onPress={() =>
                                                                                                moveField(index, -1)
                                                                                            }
                                                                                        >
                                                                                            <ArrowUp
                                                                                                aria-hidden
                                                                                                className="size-4"
                                                                                            />
                                                                                        </Button>
                                                                                        <Button
                                                                                            isIconOnly
                                                                                            aria-label={`Move ${field.label} down`}
                                                                                            className="text-muted"
                                                                                            isDisabled={
                                                                                                index ===
                                                                                                draft.fields.length - 1
                                                                                            }
                                                                                            size="sm"
                                                                                            type="button"
                                                                                            variant="ghost"
                                                                                            onPress={() =>
                                                                                                moveField(index, 1)
                                                                                            }
                                                                                        >
                                                                                            <ArrowDown
                                                                                                aria-hidden
                                                                                                className="size-4"
                                                                                            />
                                                                                        </Button>
                                                                                        <Button
                                                                                            isIconOnly
                                                                                            aria-label={`Edit ${field.label}`}
                                                                                            className="text-muted"
                                                                                            size="sm"
                                                                                            type="button"
                                                                                            variant="ghost"
                                                                                            onPress={() =>
                                                                                                openFieldDraft(index)
                                                                                            }
                                                                                        >
                                                                                            <Pencil
                                                                                                aria-hidden
                                                                                                className="size-4"
                                                                                            />
                                                                                        </Button>
                                                                                        <Button
                                                                                            isIconOnly
                                                                                            aria-label={`Delete ${field.label}`}
                                                                                            className="text-danger"
                                                                                            size="sm"
                                                                                            type="button"
                                                                                            variant="ghost"
                                                                                            onPress={() =>
                                                                                                removeField(index)
                                                                                            }
                                                                                        >
                                                                                            <Trash2
                                                                                                aria-hidden
                                                                                                className="size-4"
                                                                                            />
                                                                                        </Button>
                                                                                    </div>
                                                                                </Table.Cell>
                                                                            </Table.Row>
                                                                        ))}
                                                                    </Table.Body>
                                                                </Table.Content>
                                                            </Table.ScrollContainer>
                                                        </Table>
                                                    )}
                                                </div>
                                            </>
                                        ) : draft ? (
                                            scalarControls(draft, updateDraft)
                                        ) : null}

                                        <FormError>{draftError}</FormError>
                                        <div className="flex justify-end gap-2">
                                            <Button
                                                type="button"
                                                variant="secondary"
                                                onPress={() => {
                                                    setDraft(null);
                                                    setFieldDraft(null);
                                                    setDraftError(null);
                                                }}
                                            >
                                                Cancel
                                            </Button>
                                            <Button type="button" onPress={confirmDraft}>
                                                Save variable
                                            </Button>
                                        </div>
                                    </div>
                                </Modal.Body>
                            </>
                        )}
                    </Modal.Dialog>
                </Modal.Container>
            </Modal.Backdrop>

            <Modal.Backdrop
                isOpen={renaming !== null}
                onOpenChange={(open) => {
                    if (!open) {
                        setRenaming(null);
                        setRenameError(null);
                    }
                }}
            >
                <Modal.Container>
                    <Modal.Dialog className="w-full max-w-[calc(100vw-2rem)] sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>Rename group</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                Every variable in this group gets the new name. Leave it empty to ungroup them.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <div className="flex flex-col gap-4">
                                <TextField
                                    value={renameValue}
                                    variant="secondary"
                                    onChange={(value) => setRenameValue(value)}
                                >
                                    <Label>Group name</Label>
                                    <Input autoFocus placeholder="Slider" />
                                </TextField>
                                <FormError>{renameError}</FormError>
                                <div className="flex justify-end gap-2">
                                    <Button
                                        type="button"
                                        variant="secondary"
                                        onPress={() => {
                                            setRenaming(null);
                                            setRenameError(null);
                                        }}
                                    >
                                        Cancel
                                    </Button>
                                    <Button type="button" onPress={confirmRename}>
                                        Save group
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
