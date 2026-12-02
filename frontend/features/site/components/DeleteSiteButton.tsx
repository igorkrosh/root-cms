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
import { TriangleAlert } from "lucide-react";
import { useState, type FormEvent } from "react";

import { FormError } from "@/shared/ui/FormError";

import { siteErrorMessage } from "../errors";
import { useDeleteSite } from "../hooks";
import type { Site } from "../model";

/** Deletes a site after the name is typed; there is no undo. */
export function DeleteSiteButton({
  site,
  onDeleted,
}: {
  site: Site;
  onDeleted: () => void;
}) {
  const state = useOverlayState();
  const remove = useDeleteSite(site.id);
  const [typed, setTyped] = useState("");
  const [error, setError] = useState<string | null>(null);

  const matches = typed === site.name;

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
        onDeleted();
      },
      onError: (cause) =>
        setError(
          siteErrorMessage(cause, "Could not delete the site. Try again."),
        ),
    });
  }

  return (
    <>
      <Button variant="danger" onPress={open}>
        Delete site
      </Button>

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Icon className="bg-danger/10 text-danger">
                <TriangleAlert className="size-5" />
              </Modal.Icon>
              <Modal.Heading>Delete {site.name}?</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                The site, its domains and its content are removed forever. This
                cannot be undone.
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
                  <Label>Type {site.name} to confirm</Label>
                  <Input autoFocus placeholder={site.name} />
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
                    {remove.isPending ? "Deleting…" : "Delete site"}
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
