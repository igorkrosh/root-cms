import { useForm } from '@inertiajs/react';
import { Button, Input, Label, ListBox, Modal, Select, TextField, useOverlayState } from '@heroui/react';
import { Plus } from 'lucide-react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';

interface UserFormData {
    email: string;
    password: string;
    role: 'admin' | 'user';
    user: string;
}

/** The "New user" action and its modal form. */
export default function CreateUserButton() {
    const state = useOverlayState();
    const form = useForm<UserFormData>({ email: '', password: '', role: 'user', user: '' });

    function open() {
        form.setData({ email: '', password: '', role: 'user', user: '' });
        form.clearErrors();
        state.open();
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.post('/users', {
            preserveScroll: true,
            onSuccess: () => {
                state.close();
                form.reset();
            },
        });
    }

    return (
        <>
            <Button onPress={open}>
                <Plus aria-hidden className="size-4" />
                New user
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>New user</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                Administrators manage the panel. Users are public site accounts.
                            </p>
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
                                    isRequired
                                    type="password"
                                    value={form.data.password}
                                    variant="secondary"
                                    onChange={(password) => form.setData('password', password)}
                                >
                                    <Label>Password</Label>
                                    <Input autoComplete="new-password" placeholder="At least 12 characters" />
                                    <FormError>{form.errors.password}</FormError>
                                </TextField>

                                <div>
                                    <Select
                                        isRequired
                                        value={form.data.role}
                                        variant="secondary"
                                        onChange={(role) => form.setData('role', role === 'admin' ? 'admin' : 'user')}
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

                                <FormError>{form.errors.user}</FormError>

                                <div className="flex justify-end gap-2">
                                    <Button slot="close" type="button" variant="secondary">
                                        Cancel
                                    </Button>
                                    <Button isDisabled={form.processing} type="submit">
                                        {form.processing ? 'Creating…' : 'Create user'}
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
