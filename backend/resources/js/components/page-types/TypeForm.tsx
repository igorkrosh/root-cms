import { Card, Input, Label, ListBox, Select, TextField } from '@heroui/react';
import type { InertiaFormProps } from '@inertiajs/react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import VariableDefinitions from '@/components/variables/VariableDefinitions';
import type { List, PageTypeLayout, PageTypeVariable } from '@/shared/types';

export interface TypeFormData {
    name: string;
    versionName: string;
    comment: string;
    layout: string;
    variables: PageTypeVariable[];
    revision: number;
}

/** The editor fields of a page type: its settings and its ordered fields. */
export default function TypeForm({
    form,
    layouts,
    canManage,
    canRename,
    onSubmit,
}: {
    form: InertiaFormProps<TypeFormData>;
    layouts: List<PageTypeLayout>;
    canManage: boolean;
    canRename: boolean;
    onSubmit: (event: FormEvent<HTMLFormElement>) => void;
}) {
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

            <VariableDefinitions
                canManage={canManage}
                description="Pages of this type ask for these fields, top to bottom."
                errors={form.errors}
                variables={form.data.variables}
                onChange={(variables) => form.setData('variables', variables)}
            />
        </form>
    );
}
