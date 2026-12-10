import { Form } from '@inertiajs/react';
import { Button, Modal, useOverlayState } from '@heroui/react';
import { Trash2, TriangleAlert } from 'lucide-react';

import FormError from '@/components/FormError';
import type { PageType } from '@/shared/types';

/** Deletes a page type no page uses. */
export default function DeleteTypeButton({
    siteID,
    type,
    iconOnly = false,
}: {
    siteID: string;
    type: PageType;
    iconOnly?: boolean;
}) {
    const state = useOverlayState();

    return (
        <>
            {iconOnly ? (
                <Button
                    isIconOnly
                    aria-label={`Delete ${type.name}`}
                    className="text-danger"
                    size="sm"
                    variant="ghost"
                    onPress={() => state.open()}
                >
                    <Trash2 aria-hidden className="size-4" />
                </Button>
            ) : (
                <Button
                    className="border border-danger/40 bg-danger/10 text-danger hover:bg-danger/15"
                    size="sm"
                    variant="secondary"
                    onPress={() => state.open()}
                >
                    <Trash2 aria-hidden className="size-4" />
                    Delete
                </Button>
            )}

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Icon className="bg-danger/10 text-danger">
                                <TriangleAlert className="size-5" />
                            </Modal.Icon>
                            <Modal.Heading>Delete {type.name}?</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                The type and its field definitions are removed. Pages using it block the deletion.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action={`/sites/${siteID}/page-types/${type.id}`}
                                className="flex flex-col gap-4"
                                method="delete"
                                onSuccess={() => state.close()}
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <FormError>{errors.type}</FormError>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={processing} type="submit" variant="danger">
                                                {processing ? 'Deleting…' : 'Delete type'}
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
