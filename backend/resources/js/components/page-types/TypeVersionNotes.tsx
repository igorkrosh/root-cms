import { Card, Input, Label, TextArea, TextField } from '@heroui/react';
import type { InertiaFormProps } from '@inertiajs/react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import type { TypeFormData } from '@/components/page-types/TypeForm';

/** The name and note of the selected type version, shown beside its list. */
export default function TypeVersionNotes({
    form,
    canManage,
    versionNameErrorKey,
    onSubmit,
}: {
    form: InertiaFormProps<TypeFormData>;
    canManage: boolean;
    versionNameErrorKey: 'name' | 'version_name';
    onSubmit: (event: FormEvent<HTMLFormElement>) => void;
}) {
    const errors = form.errors as Record<string, string | undefined>;

    return (
        <form onSubmit={onSubmit}>
            <Card>
                <Card.Header>
                    <Card.Title>Version details</Card.Title>
                    <Card.Description>
                        The name and comment editors see in the versions list. Save with the button above.
                    </Card.Description>
                </Card.Header>
                <Card.Content className="grid gap-4 sm:grid-cols-2">
                    <TextField
                        isDisabled={!canManage}
                        value={form.data.versionName}
                        variant="secondary"
                        onChange={(versionName) => form.setData('versionName', versionName)}
                    >
                        <Label>Version name</Label>
                        <Input placeholder="Before the redesign" />
                        <FormError>{errors[versionNameErrorKey]}</FormError>
                    </TextField>

                    <TextField
                        isDisabled={!canManage}
                        value={form.data.comment}
                        variant="secondary"
                        onChange={(comment) => form.setData('comment', comment)}
                    >
                        <Label>Comment</Label>
                        <TextArea rows={3} placeholder="What changed and why" />
                        <FormError>{form.errors.comment}</FormError>
                    </TextField>
                </Card.Content>
            </Card>
        </form>
    );
}
