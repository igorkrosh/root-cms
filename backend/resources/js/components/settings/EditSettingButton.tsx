import { useForm } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextArea, TextField, useOverlayState } from '@heroui/react';
import { Pencil } from 'lucide-react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import type { Setting } from '@/shared/types';

interface SettingFormData {
    name: string;
    key: string;
    value: string;
    category: string;
    setting: string;
}

/** Edits a setting's name, key, category and value through a modal form. */
export default function EditSettingButton({ setting }: { setting: Setting }) {
    const state = useOverlayState();
    const form = useForm<SettingFormData>({
        name: setting.name,
        key: setting.key,
        value: setting.value,
        category: setting.category,
        setting: '',
    });

    function open() {
        form.setData({
            name: setting.name,
            key: setting.key,
            value: setting.value,
            category: setting.category,
            setting: '',
        });
        form.clearErrors();
        state.open();
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.patch(`/settings/${setting.id}`, {
            preserveScroll: true,
            onSuccess: () => state.close(),
        });
    }

    return (
        <>
            <Button
                isIconOnly
                aria-label={`Edit ${setting.key}`}
                className="text-muted"
                size="sm"
                variant="ghost"
                onPress={open}
            >
                <Pencil aria-hidden className="size-4" />
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>Edit setting</Modal.Heading>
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
                                    <Input autoFocus placeholder="Site title" />
                                    <FormError>{form.errors.name}</FormError>
                                </TextField>

                                <TextField
                                    isRequired
                                    value={form.data.key}
                                    variant="secondary"
                                    onChange={(key) => form.setData('key', key)}
                                >
                                    <Label>Key</Label>
                                    <Input autoComplete="off" placeholder="site.title" />
                                    <FormError>{form.errors.key}</FormError>
                                </TextField>

                                <TextField
                                    isRequired
                                    value={form.data.category}
                                    variant="secondary"
                                    onChange={(category) => form.setData('category', category)}
                                >
                                    <Label>Category</Label>
                                    <Input autoComplete="off" placeholder="General" />
                                    <FormError>{form.errors.category}</FormError>
                                </TextField>

                                <TextField
                                    value={form.data.value}
                                    variant="secondary"
                                    onChange={(value) => form.setData('value', value)}
                                >
                                    <Label>Value</Label>
                                    <TextArea rows={4} placeholder="The setting value" />
                                    <FormError>{form.errors.value}</FormError>
                                </TextField>

                                <FormError>{form.errors.setting}</FormError>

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
