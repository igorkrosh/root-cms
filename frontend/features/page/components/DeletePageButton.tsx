"use client";

import {
  Button,
  Form,
  Input,
  Label,
  Modal,
  TextField,
  useOverlayState,
} from "@heroui/react";
import { Trash2, TriangleAlert } from "lucide-react";
import { useState, type FormEvent } from "react";

import { FormError } from "@/shared/ui/FormError";

import { useDeletePage } from "../hooks";
import type { Page } from "../model";

/** Deletes a page after its path is typed; there is no undo. */
export function DeletePageButton({
  siteID,
  page,
  onDeleted,
  iconOnly = false,
}: {
  siteID: string;
  page: Page;
  onDeleted?: () => void;
  iconOnly?: boolean;
}) {
  const state = useOverlayState();
  const remove = useDeletePage(siteID, page.id);
  const [typed, setTyped] = useState("");
  const [error, setError] = useState<string | null>(null);

  const matches = typed === page.path;

  function open() {
    setTyped("");
    setError(null);
    state.open();
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!matches) {
      return;
    }

    setError(null);

    remove.mutate(undefined, {
      onSuccess: () => {
        state.close();
        onDeleted?.();
      },
      onError: () => setError("Could not delete the page. Try again."),
    });
  }

  return (
    <>
      {iconOnly ? (
        <Button
          isIconOnly
          aria-label={`Delete ${page.path}`}
          className="text-danger"
          size="sm"
          variant="ghost"
          onPress={open}
        >
          <Trash2 aria-hidden className="size-4" />
        </Button>
      ) : (
        <Button variant="danger" onPress={open}>
          Delete page
        </Button>
      )}

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Icon className="bg-danger/10 text-danger">
                <TriangleAlert className="size-5" />
              </Modal.Icon>
              <Modal.Heading>Delete {page.path}?</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                The page, its draft and the whole revision history are removed
                forever. The public URL stops resolving.
              </p>
            </Modal.Header>
            <Modal.Body>
              <Form className="flex flex-col gap-4" onSubmit={handleSubmit}>
                <TextField
                  isRequired
                  value={typed}
                  variant="secondary"
                  onChange={setTyped}
                >
                  <Label>Type {page.path} to confirm</Label>
                  <Input autoFocus placeholder={page.path} />
                </TextField>
                <FormError>{error}</FormError>
                <div className="flex justify-end gap-2">
                  <Button slot="close" type="button" variant="secondary">
                    Cancel
                  </Button>
                  <Button
                    isDisabled={!matches || remove.isPending}
                    type="submit"
                    variant="danger"
                  >
                    {remove.isPending ? "Deleting…" : "Delete page"}
                  </Button>
                </div>
              </Form>
            </Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </>
  );
}
