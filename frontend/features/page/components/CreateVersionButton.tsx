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
import { GitCommitHorizontal } from "lucide-react";
import { useState, type FormEvent } from "react";

import { FormError } from "@/shared/ui/FormError";

import { useCreateVersion } from "../hooks";
import type { PageVersion } from "../model";

/** Snapshots the current draft as an immutable version. */
export function CreateVersionButton({
  siteID,
  pageID,
  isDisabled = false,
  onCreated,
}: {
  siteID: string;
  pageID: string;
  isDisabled?: boolean;
  onCreated?: (version: PageVersion) => void;
}) {
  const state = useOverlayState();
  const create = useCreateVersion(siteID, pageID);
  const [error, setError] = useState<string | null>(null);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setError(null);

    create.mutate(
      { message: String(data.get("message") ?? "") },
      {
        onSuccess: (version) => {
          state.close();
          onCreated?.(version);
        },
        onError: (cause) =>
          setError(cause instanceof Error ? cause.message : "Could not create the version."),
      },
    );
  }

  return (
    <>
      <Button isDisabled={isDisabled} variant="secondary" onPress={state.open}>
        <GitCommitHorizontal aria-hidden className="size-4" />
        Create version
      </Button>

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Create version</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                A snapshot of the saved draft. It does not change the public page.
              </p>
            </Modal.Header>
            <Modal.Body>
              <Form className="flex flex-col gap-4" onSubmit={handleSubmit}>
                <TextField name="message" variant="secondary">
                  <Label>Message</Label>
                  <Input autoFocus placeholder="Before the redesign" />
                </TextField>
                <FormError>{error}</FormError>
                <div className="flex justify-end gap-2">
                  <Button slot="close" type="button" variant="secondary">
                    Cancel
                  </Button>
                  <Button isDisabled={create.isPending} type="submit">
                    {create.isPending ? "Creating…" : "Create version"}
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
