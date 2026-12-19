import { useForm } from '@inertiajs/react';
import { Button, Checkbox, Input, Label, ListBox, Modal, Select, TextField, useOverlayState } from '@heroui/react';
import { Pencil } from 'lucide-react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import type { UserAccount } from '@/shared/types';

interface UserFormData {
    email: string;
    password: string;
    role: string;
    is_active: boolean;
    user: string;
}

/** Edits an account's email, role, status and password through a modal form. */
export default function EditUserButton({ user }: { user: UserAccount }) {
    const state = useOverlayState();
    const form = useForm<UserFormData>({
        email: user.email,
        password: '',
        role: user.role,
        is_active: user.is_active,
        user: '',
    });

    function open() {
        form.setData({
            email: user.email,
            password: '',
            role: user.role,
            is_active: user.is_active,
            user: '',
        });
        form.clearErrors();
        state.open();
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.patch(`/users/${user.id}`, {
            preserveScroll: true,
            onSuccess: () => state.close(),
        });
    }

    return (
        <>
            <div className="flex justify-end">
                <Button
                    isIconOnly
                    aria-label={`Edit ${user.email}`}
                    className="text-muted"
                    size="sm"
                    variant="ghost"
                    onPress={open}
                >
                    <Pencil aria-hidden className="size-4" />
                </Button>
            </div>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>Edit user</Modal.Heading>
                        </Modal.Header>
                        <Modal.Body>
                            <form className="flex flex-col gap-4" onSubmit={submit}>
                                <TextField
                                    isRequired
                                    type="email"
                                    value={form.data.email}
                                    variant="secondary"
                                    onChange={(email) => form.setData('email', email)}
                                >
                                    <Label>Email</Label>
                                    <Input autoComplete="off" autoFocus placeholder="user@example.com" />
                                    <FormError>{form.errors.email}</FormError>
                                </TextField>

                                <TextField
                                    type="password"
                                    value={form.data.password}
                                    variant="secondary"
                                    onChange={(password) => form.setData('password', password)}
                                >
                                    <Label>New password</Label>
                                    <Input
                                        autoComplete="new-password"
                                        placeholder="Leave blank to keep the current password"
                                    />
                                    <FormError>{form.errors.password}</FormError>
                                </TextField>

                                <div>
                                    <Select
                                        isRequired
                                        value={form.data.role}
                                        variant="secondary"
                                        onChange={(role) => form.setData('role', String(role))}
                                    >
                                        <Label>Role</Label>
                                        <Select.Trigger>
                                            <Select.Value />
                                            <Select.Indicator />
                                        </Select.Trigger>
                                        <Select.Popover>
                                            <ListBox>
                                                <ListBox.Item id="user" textValue="User">
                                                    User
                                                    <ListBox.ItemIndicator />
                                                </ListBox.Item>
                                                <ListBox.Item id="admin" textValue="Administrator">
                                                    Administrator
                                                    <ListBox.ItemIndicator />
                                                </ListBox.Item>
                                            </ListBox>
                                        </Select.Popover>
                                    </Select>
                                    <FormError>{form.errors.role}</FormError>
                                </div>

                                <div>
                                    <Checkbox
                                        id={`active-${user.id}`}
                                        isSelected={form.data.is_active}
                                        name="is_active"
                                        variant="secondary"
                                        onChange={(isActive) => form.setData('is_active', isActive)}
                                    >
                                        <Checkbox.Content>
                                            <Checkbox.Control className="size-5">
                                                <Checkbox.Indicator />
                                            </Checkbox.Control>
                                            Active
                                        </Checkbox.Content>
                                    </Checkbox>
                                    <FormError>{form.errors.is_active}</FormError>
                                </div>

                                <FormError>{form.errors.user}</FormError>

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
