import { Form } from '@inertiajs/react';
import { Button, Input, Label, ListBox, Modal, Select, TextField, useOverlayState } from '@heroui/react';
import { Pencil } from 'lucide-react';

import FormError from '@/components/FormError';
import type { List, Site, Theme } from '@/shared/types';

/** Edits a site's name and theme through a modal form. */
export default function EditSiteButton({ site, themes }: { site: Site; themes: List<Theme> }) {
    const state = useOverlayState();
    const options = themes.items.some((theme) => theme.name === site.theme)
        ? themes.items
        : [{ name: site.theme, title: `${site.theme} (unavailable)` }, ...themes.items];

    return (
        <>
            <Button variant="secondary" onPress={() => state.open()}>
                <Pencil aria-hidden className="size-4" />
                Edit
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>Edit site</Modal.Heading>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action={`/sites/${site.id}`}
                                className="flex flex-col gap-4"
                                method="patch"
                                onSuccess={() => state.close()}
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <TextField isRequired defaultValue={site.name} name="name" variant="secondary">
                                            <Label>Name</Label>
                                            <Input autoFocus placeholder="Site A" />
                                            <FormError>{errors.name}</FormError>
                                        </TextField>
                                        <div>
                                            <Select
                                                defaultSelectedKey={site.theme}
                                                isRequired
                                                name="theme"
                                                variant="secondary"
                                            >
                                                <Label>Theme</Label>
                                                <Select.Trigger>
                                                    <Select.Value />
                                                    <Select.Indicator />
                                                </Select.Trigger>
                                                <Select.Popover>
                                                    <ListBox>
                                                        {options.map((theme) => (
                                                            <ListBox.Item
                                                                key={theme.name}
                                                                id={theme.name}
                                                                textValue={theme.title}
                                                            >
                                                                {theme.title}
                                                                <ListBox.ItemIndicator />
                                                            </ListBox.Item>
                                                        ))}
                                                    </ListBox>
                                                </Select.Popover>
                                            </Select>
                                            <FormError>{errors.theme}</FormError>
                                        </div>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={processing} type="submit">
                                                {processing ? 'Saving…' : 'Save'}
                                            </Button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        </Modal.Body>
                    </Modal.Dialog>
                </Modal.Container>
            </Modal.Backdrop>
        </>
    );
}
