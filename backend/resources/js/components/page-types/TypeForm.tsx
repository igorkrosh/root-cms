import { useForm } from '@inertiajs/react';
import { Button, Input, Label, ListBox, Select, TextField } from '@heroui/react';
import { Plus, Save, Trash2 } from 'lucide-react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import type { List, PageType, PageTypeLayout, PageTypeVariable } from '@/shared/types';

interface FormData {
    name: string;
    layout: string;
    variables: PageTypeVariable[];
}

/** Edits a page type: its name, layout and text variables. */
export default function TypeForm({
    siteID,
    layouts,
    type,
    canManage,
}: {
    siteID: string;
    layouts: List<PageTypeLayout>;
    type: PageType;
    canManage: boolean;
}) {
    const form = useForm<FormData>({
        name: type.name,
        layout: type.layout,
        variables: type.variables,
    });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.put(`/sites/${siteID}/page-types/${type.id}`, { preserveScroll: true });
    }

    function updateVariable(index: number, patch: Partial<PageTypeVariable>) {
        form.setData(
            'variables',
            form.data.variables.map((item, position) => (position === index ? { ...item, ...patch } : item)),
        );
    }

    return (
        <form className="flex flex-col gap-6" onSubmit={submit}>
            <div className="grid gap-4 sm:grid-cols-2">
                <TextField
                    isDisabled={!canManage}
                    isRequired
                    value={form.data.name}
                    variant="secondary"
                    onChange={(name) => form.setData('name', name)}
                >
                    <Label>Name</Label>
                    <Input placeholder="News" />
                    <FormError>{form.errors.name}</FormError>
                </TextField>

                <div>
                    <Select
                        isDisabled={!canManage}
                        value={form.data.layout}
                        variant="secondary"
                        onChange={(layout) => form.setData('layout', String(layout ?? type.layout))}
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
            </div>

            <div className="flex flex-col gap-3">
                <div className="flex items-center justify-between">
                    <span className="text-sm font-medium">Text variables</span>
                    <Button
                        isDisabled={!canManage}
                        size="sm"
                        type="button"
                        variant="secondary"
                        onPress={() => form.setData('variables', [...form.data.variables, { key: '', label: '' }])}
                    >
                        <Plus aria-hidden className="size-4" />
                        Add variable
                    </Button>
                </div>

                {form.data.variables.length === 0 ? (
                    <p className="text-sm text-muted">No variables yet. The page renders without content fields.</p>
                ) : null}

                {form.data.variables.map((variable, index) => (
                    <div className="grid items-start gap-2 sm:grid-cols-[1fr_1fr_auto]" key={index}>
                        <TextField
                            isDisabled={!canManage}
                            value={variable.key}
                            variant="secondary"
                            onChange={(key) => updateVariable(index, { key })}
                        >
                            <Label className="sr-only">Key</Label>
                            <Input placeholder="lead" />
                            <FormError>{form.errors[`variables.${index}.key`]}</FormError>
                        </TextField>
                        <TextField
                            isDisabled={!canManage}
                            value={variable.label}
                            variant="secondary"
                            onChange={(label) => updateVariable(index, { label })}
                        >
                            <Label className="sr-only">Label</Label>
                            <Input placeholder="Lead" />
                            <FormError>{form.errors[`variables.${index}.label`]}</FormError>
                        </TextField>
                        <Button
                            isDisabled={!canManage}
                            isIconOnly
                            aria-label="Remove variable"
                            size="sm"
                            type="button"
                            variant="ghost"
                            onPress={() =>
                                form.setData(
                                    'variables',
                                    form.data.variables.filter((_, position) => position !== index),
                                )
                            }
                        >
                            <Trash2 aria-hidden className="size-4" />
                        </Button>
                    </div>
                ))}

                <FormError>{form.errors.variables}</FormError>
            </div>

            {canManage ? (
                <div className="flex justify-end">
                    <Button isDisabled={form.processing} type="submit">
                        <Save aria-hidden className="size-4" />
                        {form.processing ? 'Saving…' : 'Save'}
                    </Button>
                </div>
            ) : null}
        </form>
    );
}
