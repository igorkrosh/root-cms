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
import { Pencil } from "lucide-react";
import { useState, type FormEvent } from "react";

import { FormError } from "@/shared/ui/FormError";

import { siteErrorMessage } from "../errors";
import { useRenameSite } from "../hooks";
import type { Site } from "../model";

/** Renames a site through a modal form. */
export function EditSiteButton({ site }: { site: Site }) {
  const state = useOverlayState();
  const rename = useRenameSite(site.id);
  const [name, setName] = useState(site.name);
  const [error, setError] = useState<string | null>(null);

  function open() {
    setName(site.name);
    setError(null);
    state.open();
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);

    rename.mutate(
      { name },
      {
        onSuccess: () => state.close(),
        onError: (cause) =>
          setError(
            siteErrorMessage(cause, "Could not rename the site. Try again."),
          ),
      },
    );
  }

  return (
    <>
      <Button variant="secondary" onPress={open}>
        <Pencil aria-hidden className="size-4" />
        Edit
      </Button>

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Edit site</Modal.Heading>
            </Modal.Header>
            <Modal.Body>
              <Form className="flex flex-col gap-4" onSubmit={handleSubmit}>
                <TextField
                  isRequired
                  value={name}
                  variant="secondary"
                  onChange={setName}
                >
                  <Label>Name</Label>
                  <Input autoFocus placeholder="Site A" />
                </TextField>
                <FormError>{error}</FormError>
                <div className="flex justify-end gap-2">
                  <Button slot="close" type="button" variant="secondary">
                    Cancel
                  </Button>
                  <Button isDisabled={rename.isPending} type="submit">
                    {rename.isPending ? "Saving…" : "Save"}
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
