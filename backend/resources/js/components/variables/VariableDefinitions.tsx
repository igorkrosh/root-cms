import { Button, Input, Label, ListBox, Modal, Select, Table, Tabs, TextArea, TextField } from '@heroui/react';
import { ArrowDown, ArrowUp, Pencil, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';

import FormError from '@/components/FormError';
import type { PageTypeVariable, StoredFile, VariableOption, VariableValue } from '@/shared/types';
import SelectField from '@/components/variables/SelectField';
import VariableValueField from '@/components/variables/VariableValueField';

type VariableType = 'text' | 'textarea' | 'number' | 'select' | 'image' | 'file' | 'array';

interface Draft {
    index: number | null;
    key: string;
    label: string;
    type: VariableType;
    decimal: boolean;
    min: string;
    max: string;
    step: string;
    options: VariableOption[];
    extensions: string;
    defaultValue: string;
    maxItems: string;
    fields: PageTypeVariable[];
    group: string;
}

interface VariableCategory {
    key: string;
    label: string;
    group: string;
    indices: number[];
}

const keyPattern = /^[a-z][a-z0-9_]*$/;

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
        case 'textarea':
            return 'Textarea';
        case 'number':
            return 'Number';
        case 'select':
            return 'Select';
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

function emptyValue(variable: Pick<PageTypeVariable, 'type'>): VariableValue {
    return variable.type === 'array' ? [] : '';
}

function hasRequiredValue(type: PageTypeVariable['type'], value: VariableValue): boolean {
    if (type === 'array') {
        return Array.isArray(value) && value.length > 0;
    }

    return typeof value === 'string' && value.trim() !== '';
}

function trimArrayValue(value: VariableValue, fields: PageTypeVariable[]): VariableValue {
    if (!Array.isArray(value)) {
        return [];
    }

    return value.map((item) =>
        Object.fromEntries(
            fields.map((field) => {
                const raw = item[field.key];

                return [field.key, typeof raw === 'string' ? raw : field.default];
            }),
        ),
    );
}

function valuePreview(variable: PageTypeVariable, value: VariableValue | undefined, files: StoredFile[]): string {
    if (variable.type === 'array') {
        return `${Array.isArray(value) ? value.length : 0} items`;
    }
    const text = typeof value === 'string' ? value : variable.default;
    if (variable.type === 'image' || variable.type === 'file') {
        const file = files.find((item) => item.id === text);

        return file ? file.name || file.url : text === '' ? '—' : 'File';
    }
    if (variable.type === 'select') {
        const option = variable.settings?.options?.find((item) => item.value === text);

        return option ? option.label : text === '' ? '—' : text;
    }

    return text === '' ? '—' : text;
}

function valueError(errors: Record<string, string | undefined>, key: string): string | undefined {
    const prefix = `variables.${key}`;
    const found = Object.keys(errors).find((name) => name === prefix || name.startsWith(`${prefix}.`));

    return found ? errors[found] : undefined;
}

/** Edits the ordered variable definitions shared by page types and globals. */
export default function VariableDefinitions({
    variables,
    values,
    files = [],
    siteID = '',
    errors,
    canManage,
    description = 'Fields editors fill, top to bottom.',
    onChange,
}: {
    variables: PageTypeVariable[];
    values?: Record<string, VariableValue>;
    files?: StoredFile[];
    siteID?: string;
    errors: Record<string, string | undefined>;
    canManage: boolean;
    description?: string;
    onChange: (variables: PageTypeVariable[], values?: Record<string, VariableValue>) => void;
}) {
    const [draft, setDraft] = useState<Draft | null>(null);
    const [draftValue, setDraftValue] = useState<VariableValue>('');
    const [fieldDraft, setFieldDraft] = useState<Draft | null>(null);
    const [draftError, setDraftError] = useState<string | null>(null);
    const [renaming, setRenaming] = useState<string | null>(null);
    const [renameValue, setRenameValue] = useState('');
    const [renameError, setRenameError] = useState<string | null>(null);
    const [selectedCategory, setSelectedCategory] = useState<string | null>(null);

    const existingGroups = Array.from(
        new Set(variables.map((variable) => variable.group).filter((group) => group !== '')),
    );
    const categories: VariableCategory[] = [];
    for (const [index, variable] of variables.entries()) {
        const key = variable.group === '' ? '__uncategorized' : `group:${variable.group}`;
        const category = categories.find((item) => item.key === key);
        if (category) {
            category.indices.push(index);
        } else {
            categories.push({
                key,
                label: variable.group === '' ? 'Uncategorized' : variable.group,
                group: variable.group,
                indices: [index],
            });
        }
    }

    const selectedKey =
        selectedCategory !== null && categories.some((category) => category.key === selectedCategory)
            ? selectedCategory
            : categories[0]?.key;

    function moveWithinGroup(index: number, delta: number) {
        const target = index + delta;
        if (target < 0 || target >= variables.length || variables[target].group !== variables[index].group) {
            return;
        }
        const next = [...variables];
        [next[index], next[target]] = [next[target], next[index]];
        onChange(next);
    }

    function moveUngrouped(index: number, delta: number, indices: number[]) {
        const position = indices.indexOf(index);
        const target = indices[position + delta];
        if (position < 0 || target === undefined) {
            return;
        }
        const next = [...variables];
        [next[index], next[target]] = [next[target], next[index]];
        onChange(next);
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
        onChange(
            variables.map((variable) => (variable.group === renaming ? { ...variable, group: nextName } : variable)),
        );
        setRenaming(null);
        setRenameError(null);
    }

    function remove(index: number) {
        const next = variables.filter((_, position) => position !== index);
        if (values === undefined) {
            onChange(next);

            return;
        }
        const nextValues = { ...values };
        delete nextValues[variables[index].key];
        onChange(next, nextValues);
    }

    function openDraft(index: number | null) {
        const variable = index === null ? null : variables[index];
        const settings = variable?.settings ?? null;
        const step = settings?.step ?? null;

        setDraftError(null);
        setFieldDraft(null);
        setDraftValue(variable && values ? (values[variable.key] ?? emptyValue(variable)) : '');
        setDraft({
            index,
            key: variable?.key ?? '',
            label: variable?.label ?? '',
            type: variable?.type ?? 'text',
            decimal: step !== null && Number(step) !== 1,
            min: settings?.min ?? '',
            max: settings?.max ?? '',
            step: step !== null && Number(step) !== 1 ? step : '0.1',
            options: settings?.options ?? [],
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
        if (target.type === 'select') {
            const options: VariableOption[] = [];
            const seen = new Set<string>();
            for (const option of target.options) {
                const value = option.value.trim();
                const label = option.label.trim();
                if (value === '' && label === '') {
                    continue;
                }
                if (value === '') {
                    return { settings: null, error: 'Select option values are required.' };
                }
                if (label === '') {
                    return { settings: null, error: 'Select option labels are required.' };
                }
                if (value.length > 100) {
                    return { settings: null, error: 'Select option values are at most 100 characters.' };
                }
                if (label.length > 200) {
                    return { settings: null, error: 'Select option labels are at most 200 characters.' };
                }
                if (seen.has(value)) {
                    return { settings: null, error: 'Select option values must be unique.' };
                }
                seen.add(value);
                options.push({ value, label });
            }
            if (options.length === 0) {
                return { settings: null, error: 'Add at least one option.' };
            }
            if (options.length > 100) {
                return { settings: null, error: 'A select accepts at most 100 options.' };
            }
            const defaultValue = target.defaultValue.trim();
            if (defaultValue !== '' && !seen.has(defaultValue)) {
                return { settings: null, error: 'The default value must be one of the options.' };
            }

            return {
                settings: {
                    min: null,
                    max: null,
                    step: null,
                    options,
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
        if (variables.some((item, position) => item.key === key && position !== draft.index)) {
            setDraftError('Variable keys must be unique.');
            return;
        }

        const next = [...variables];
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

        if (values !== undefined && !hasRequiredValue(draft.type, draftValue)) {
            setDraftError('Value is required.');
            return;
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
        if (values === undefined) {
            onChange(next);
        } else {
            const nextValues = { ...values };
            if (draft.index !== null) {
                delete nextValues[variables[draft.index].key];
            }
            nextValues[key] =
                draft.type === 'array'
                    ? trimArrayValue(draftValue, draft.fields)
                    : Array.isArray(draftValue)
                      ? ''
                      : draftValue;
            onChange(next, nextValues);
        }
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
            options: settings?.options ?? [],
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

    function scalarControls(target: Draft, update: (patch: Partial<Draft>) => void, showDefault: boolean) {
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

                {target.type === 'select' ? (
                    <div className="flex flex-col gap-2">
                        <div className="flex items-center justify-between gap-2">
                            <Label>Options</Label>
                            <Button
                                size="sm"
                                type="button"
                                variant="secondary"
                                onPress={() => update({ options: [...target.options, { value: '', label: '' }] })}
                            >
                                <Plus aria-hidden className="size-4" />
                                Add option
                            </Button>
                        </div>
                        {target.options.length === 0 ? (
                            <p className="text-sm text-muted">Add at least one option.</p>
                        ) : (
                            target.options.map((option, index) => (
                                <div key={index} className="grid items-end gap-2 sm:grid-cols-[1fr_1fr_auto]">
                                    <TextField
                                        isRequired
                                        value={option.value}
                                        variant="secondary"
                                        onChange={(value) =>
                                            update({
                                                options: target.options.map((item, position) =>
                                                    position === index ? { ...item, value } : item,
                                                ),
                                            })
                                        }
                                    >
                                        <Label>Value</Label>
                                        <Input placeholder="dark" />
                                    </TextField>
                                    <TextField
                                        isRequired
                                        value={option.label}
                                        variant="secondary"
                                        onChange={(label) =>
                                            update({
                                                options: target.options.map((item, position) =>
                                                    position === index ? { ...item, label } : item,
                                                ),
                                            })
                                        }
                                    >
                                        <Label>Label</Label>
                                        <Input placeholder="Dark" />
                                    </TextField>
                                    <Button
                                        isIconOnly
                                        aria-label={`Remove option ${index + 1}`}
                                        className="text-danger"
                                        size="sm"
                                        type="button"
                                        variant="ghost"
                                        onPress={() =>
                                            update({
                                                options: target.options.filter((_, position) => position !== index),
                                            })
                                        }
                                    >
                                        <Trash2 aria-hidden className="size-4" />
                                    </Button>
                                </div>
                            ))
                        )}
                    </div>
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

                {!showDefault || target.type === 'image' || target.type === 'file' ? null : target.type === 'select' ? (
                    <SelectField
                        label="Default value"
                        options={target.options
                            .map((option) => ({ value: option.value.trim(), label: option.label.trim() }))
                            .filter(
                                (option, index, list) =>
                                    option.value !== '' &&
                                    list.findIndex((other) => other.value === option.value) === index,
                            )}
                        value={target.defaultValue}
                        onChange={(defaultValue) => update({ defaultValue })}
                    />
                ) : (
                    <TextField
                        value={target.defaultValue}
                        variant="secondary"
                        onChange={(defaultValue) => update({ defaultValue })}
                    >
                        <Label>Default value</Label>
                        {target.type === 'textarea' ? (
                            <TextArea rows={4} placeholder="Optional" />
                        ) : (
                            <Input
                                placeholder="Optional"
                                step="any"
                                type={target.type === 'number' ? 'number' : 'text'}
                            />
                        )}
                    </TextField>
                )}
            </>
        );
    }

    function renderVariableRow(
        variable: PageTypeVariable,
        index: number,
        upDisabled: boolean,
        downDisabled: boolean,
        onUp: () => void,
        onDown: () => void,
    ) {
        return (
            <Table.Row key={`${variable.key}-${index}`}>
                <Table.Cell>
                    <div className="font-medium text-foreground">{variable.label}</div>
                    <FormError>{errors[`variables.${index}.label`]}</FormError>
                </Table.Cell>
                <Table.Cell className="w-[180px]">
                    <code className="text-sm text-muted">{variable.key}</code>
                    <FormError>{errors[`variables.${index}.key`]}</FormError>
                </Table.Cell>
                <Table.Cell className="w-[140px]">
                    <span className="text-sm text-muted">
                        {variable.type === 'array'
                            ? `Array · ${variable.settings?.fields?.length ?? 0} fields`
                            : typeLabel(variable.type)}
                    </span>
                </Table.Cell>
                {values === undefined ? null : (
                    <Table.Cell>
                        <div className="max-w-[260px] truncate text-sm text-foreground">
                            {valuePreview(variable, values[variable.key], files)}
                        </div>
                        <FormError>{valueError(errors, variable.key)}</FormError>
                    </Table.Cell>
                )}
                <Table.Cell className="w-[200px]">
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

    function renderVariableTable(category: VariableCategory) {
        return (
            <div className="flex flex-col gap-3">
                {category.group === '' ? null : (
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <h3 className="text-sm font-semibold text-foreground">{category.label}</h3>
                        {canManage ? (
                            <Button
                                aria-label={`Edit group ${category.group}`}
                                size="sm"
                                type="button"
                                variant="secondary"
                                onPress={() => openRename(category.group)}
                            >
                                <Pencil aria-hidden className="size-4" />
                                Edit
                            </Button>
                        ) : null}
                    </div>
                )}
                <Table>
                    <Table.ScrollContainer>
                        <Table.Content
                            aria-label={`${category.label} variables`}
                            className={values === undefined ? 'min-w-[860px]' : 'min-w-[1100px]'}
                        >
                            <Table.Header>
                                <Table.Column isRowHeader>Name</Table.Column>
                                <Table.Column className="w-[180px]">Key</Table.Column>
                                <Table.Column className="w-[140px]">Type</Table.Column>
                                {values === undefined ? null : <Table.Column className="w-[240px]">Value</Table.Column>}
                                <Table.Column className="w-[200px]">
                                    <span className="sr-only">Actions</span>
                                </Table.Column>
                            </Table.Header>
                            <Table.Body>
                                {category.indices.map((index, offset) => {
                                    const variable = variables[index];
                                    const move =
                                        category.group === ''
                                            ? (delta: number) => moveUngrouped(index, delta, category.indices)
                                            : (delta: number) => moveWithinGroup(index, delta);

                                    return renderVariableRow(
                                        variable,
                                        index,
                                        offset === 0,
                                        offset === category.indices.length - 1,
                                        () => move(-1),
                                        () => move(1),
                                    );
                                })}
                            </Table.Body>
                        </Table.Content>
                    </Table.ScrollContainer>
                </Table>
            </div>
        );
    }

    return (
        <>
            <section className="flex flex-col gap-3">
                <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="min-w-0 space-y-1">
                        <h2 className="text-lg font-semibold tracking-tight">Variables</h2>
                        <p className="text-sm text-muted">{description}</p>
                    </div>
                    {canManage ? (
                        <Button size="sm" type="button" variant="secondary" onPress={() => openDraft(null)}>
                            <Plus aria-hidden className="size-4" />
                            Add variable
                        </Button>
                    ) : null}
                </div>

                {variables.length === 0 ? (
                    <p className="text-sm text-muted">No variables yet.</p>
                ) : categories.length === 1 ? (
                    renderVariableTable(categories[0])
                ) : (
                    <Tabs
                        align="start"
                        className="w-full items-start"
                        orientation="vertical"
                        selectedKey={selectedKey}
                        style={{ flexDirection: 'row-reverse' }}
                        variant="secondary"
                        onSelectionChange={(key) => setSelectedCategory(key == null ? null : String(key))}
                    >
                        <Tabs.ListContainer className="w-48 shrink-0">
                            <Tabs.List aria-label="Variable groups">
                                {categories.map((category) => (
                                    <Tabs.Tab key={category.key} id={category.key}>
                                        {category.label}
                                        <Tabs.Indicator />
                                    </Tabs.Tab>
                                ))}
                            </Tabs.List>
                        </Tabs.ListContainer>
                        {categories.map((category) => (
                            <Tabs.Panel key={category.key} className="min-w-0 flex-1 ps-0 ms-0" id={category.key}>
                                {renderVariableTable(category)}
                            </Tabs.Panel>
                        ))}
                    </Tabs>
                )}

                <FormError>{errors.variables}</FormError>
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
                                                        type === 'textarea'
                                                            ? 'textarea'
                                                            : type === 'number'
                                                              ? 'number'
                                                              : type === 'select'
                                                                ? 'select'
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
                                                    <ListBox.Item id="textarea" textValue="Textarea">
                                                        Textarea
                                                        <ListBox.ItemIndicator />
                                                    </ListBox.Item>
                                                    <ListBox.Item id="number" textValue="Number">
                                                        Number
                                                        <ListBox.ItemIndicator />
                                                    </ListBox.Item>
                                                    <ListBox.Item id="select" textValue="Select">
                                                        Select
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
                                        {scalarControls(fieldDraft, updateFieldDraft, true)}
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
                                        {values === undefined
                                            ? 'The key is what layouts read; the label is what editors see. An empty value falls back to the default.'
                                            : 'The key is what layouts read; the label is what editors see, and the value is shown on the site right after saving.'}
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
                                                onChange={(type) => {
                                                    const nextType =
                                                        type === 'textarea'
                                                            ? 'textarea'
                                                            : type === 'number'
                                                              ? 'number'
                                                              : type === 'select'
                                                                ? 'select'
                                                                : type === 'image'
                                                                  ? 'image'
                                                                  : type === 'file'
                                                                    ? 'file'
                                                                    : type === 'array'
                                                                      ? 'array'
                                                                      : 'text';
                                                    updateDraft({ type: nextType });
                                                    if (nextType !== draft?.type) {
                                                        setDraftValue(nextType === 'array' ? [] : '');
                                                    }
                                                }}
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
                                                        <ListBox.Item id="textarea" textValue="Textarea">
                                                            Textarea
                                                            <ListBox.ItemIndicator />
                                                        </ListBox.Item>
                                                        <ListBox.Item id="number" textValue="Number">
                                                            Number
                                                            <ListBox.ItemIndicator />
                                                        </ListBox.Item>
                                                        <ListBox.Item id="select" textValue="Select">
                                                            Select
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
                                            scalarControls(draft, updateDraft, values === undefined)
                                        ) : null}

                                        {draft && values !== undefined ? (
                                            <VariableValueField
                                                errors={errors}
                                                files={files}
                                                isDisabled={!canManage}
                                                isRequired
                                                label="Value"
                                                path={`variables.${draft.key}`}
                                                siteID={siteID}
                                                value={draftValue}
                                                variable={{
                                                    key: draft.key,
                                                    label: draft.label,
                                                    type: draft.type,
                                                    default: draft.defaultValue,
                                                    group: draft.group,
                                                    settings:
                                                        draft.type === 'array'
                                                            ? {
                                                                  min: null,
                                                                  max: null,
                                                                  step: null,
                                                                  fields: draft.fields,
                                                              }
                                                            : scalarSettings(draft).settings,
                                                }}
                                                onChange={setDraftValue}
                                            />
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
        </>
    );
}
