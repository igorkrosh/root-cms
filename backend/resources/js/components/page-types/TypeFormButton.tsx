import { useForm } from '@inertiajs/react';
import { Button, Input, Label, ListBox, Modal, Select, TextField, useOverlayState } from '@heroui/react';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import type { List, PageType, PageTypeLayout, PageTypeVariable } from '@/shared/types';

interface FormData {
    name: string;
    layout: string;
    variables: PageTypeVariable[];
}

/** Creates a page type or edits one: its name, layout and text variables. */
export default function TypeFormButton({
    siteID,
    layouts,
    type,
}: {
    siteID: string;
    layouts: List<PageTypeLayout>;
    type?: PageType;
}) {
    const state = useOverlayState();
    const defaultLayout = layouts.items[0]?.name ?? 'base';
    const form = useForm<FormData>({
        name: type?.name ?? '',
        layout: type?.layout ?? defaultLayout,
        variables: type?.variables ?? [],
    });

    function open() {
        form.setData({
            name: type?.name ?? '',
            layout: type?.layout ?? defaultLayout,
            variables: type?.variables ?? [],
        });
        form.clearErrors();
        state.open();
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        const options = { preserveScroll: true, onSuccess: () => state.close() };
        if (type) {
            form.put(`/sites/${siteID}/page-types/${type.id}`, options);
        } else {
            form.post(`/sites/${siteID}/page-types`, options);
        }
    }

    function updateVariable(index: number, patch: Partial<PageTypeVariable>) {
        form.setData(
            'variables',
            form.data.variables.map((item, position) => (position === index ? { ...item, ...patch } : item)),
        );
    }

    return (
        <>
            {type ? (
                <Button size="sm" variant="secondary" onPress={open}>
                    <Pencil aria-hidden className="size-4" />
                    Edit
                </Button>
            ) : (
                <Button onPress={open}>
                    <Plus aria-hidden className="size-4" />
                    New type
                </Button>
            )}

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-lg">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>{type ? 'Edit type' : 'New page type'}</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                Pages of this type render through its layout and ask editors for these text fields.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <form className="flex flex-col gap-4" onSubmit={submit}>
                                <TextField
                                    isRequired
                                    value={form.data.name}
                                    variant="secondary"
                                    onChange={(name) => form.setData('name', name)}
                                >
                                    <Label>Name</Label>
                                    <Input autoFocus placeholder="News" />
                                    <FormError>{form.errors.name}</FormError>
                                </TextField>

                                <Select
                                    value={form.data.layout}
                                    variant="secondary"
                                    onChange={(layout) => form.setData('layout', String(layout ?? defaultLayout))}
                                >
                                    <Label>Layout</Label>
                                    <Select.Trigger>
                                        <Select.Value />
                                        <Select.Indicator />
                                    </Select.Trigger>
                                    <Select.Popover>
                                        <ListBox>
                                            {layouts.items.map((layout) => (
                                                <ListBox.Item
                                                    key={layout.name}
                                                    id={layout.name}
                                                    textValue={layout.title}
                                                >
                                                    {layout.title}
                                                    <ListBox.ItemIndicator />
                                                </ListBox.Item>
                                            ))}
                                        </ListBox>
                                    </Select.Popover>
                                </Select>
                                <FormError>{form.errors.layout}</FormError>

                                <div className="flex flex-col gap-3">
                                    <div className="flex items-center justify-between">
                                        <span className="text-sm font-medium">Text variables</span>
                                        <Button
                                            size="sm"
                                            type="button"
                                            variant="secondary"
                                            onPress={() =>
                                                form.setData('variables', [
                                                    ...form.data.variables,
                                                    { key: '', label: '' },
                                                ])
                                            }
                                        >
                                            <Plus aria-hidden className="size-4" />
                                            Add variable
                                        </Button>
                                    </div>

                                    {form.data.variables.length === 0 ? (
                                        <p className="text-sm text-muted">
                                            No variables yet. The page renders without content fields.
                                        </p>
                                    ) : null}

                                    {form.data.variables.map((variable, index) => (
                                        <div className="flex items-start gap-2" key={index}>
                                            <TextField
                                                value={variable.key}
                                                variant="secondary"
                                                onChange={(key) => updateVariable(index, { key })}
                                            >
                                                <Label className="sr-only">Key</Label>
                                                <Input placeholder="lead" />
                                                <FormError>{form.errors[`variables.${index}.key`]}</FormError>
                                            </TextField>
                                            <TextField
                                                value={variable.label}
                                                variant="secondary"
                                                onChange={(label) => updateVariable(index, { label })}
                                            >
                                                <Label className="sr-only">Label</Label>
                                                <Input placeholder="Lead" />
                                                <FormError>{form.errors[`variables.${index}.label`]}</FormError>
                                            </TextField>
                                            <Button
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

                                <div className="flex justify-end gap-2">
                                    <Button slot="close" type="button" variant="secondary">
                                        Cancel
                                    </Button>
                                    <Button isDisabled={form.processing} type="submit">
                                        {form.processing ? 'Saving…' : 'Save'}
                                    </Button>
                                </div>
                            </form>
                        </Modal.Body>
                    </Modal.Dialog>
                </Modal.Container>
            </Modal.Backdrop>
        </>
    );
}
