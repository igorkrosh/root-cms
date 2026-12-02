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
import { Plus } from "lucide-react";
import { useState, type FormEvent } from "react";

import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

import { useCreateSite } from "../hooks";
import type { Site } from "../model";

/** The "New site" action and its modal form. */
export function CreateSiteButton({
  onCreated,
}: {
  onCreated?: (site: Site) => void;
}) {
  const state = useOverlayState();
  const create = useCreateSite();
  const [error, setError] = useState<string | null>(null);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const data = new FormData(event.currentTarget);
    setError(null);

    create.mutate(
      {
        name: String(data.get("name") ?? ""),
        host: String(data.get("host") ?? ""),
      },
      {
        onSuccess: (site) => {
          state.close();
          onCreated?.(site);
        },
        onError: (cause) => setError(createSiteError(cause)),
      },
    );
  }

  return (
    <>
      <Button onPress={state.open}>
        <Plus aria-hidden className="size-4" />
        New site
      </Button>

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>New site</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                The site opens on its primary domain. More domains can be added later.
              </p>
            </Modal.Header>
            <Modal.Body>
              <Form className="flex flex-col gap-4" onSubmit={handleSubmit}>
                <TextField isRequired name="name" variant="secondary">
                  <Label>Name</Label>
                  <Input autoFocus placeholder="Site A" />
                </TextField>
                <TextField isRequired name="host" variant="secondary">
                  <Label>Primary domain</Label>
                  <Input placeholder="site-a.localhost" />
                </TextField>
                <FormError>{error}</FormError>
                <div className="flex justify-end gap-2">
                  <Button slot="close" type="button" variant="secondary">
                    Cancel
                  </Button>
                  <Button isDisabled={create.isPending} type="submit">
                    {create.isPending ? "Creating…" : "Create site"}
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

function createSiteError(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case "host_taken":
        return "This domain already belongs to a site.";
      case "forbidden":
        return "You do not have permission to create sites.";
      default:
        return error.message;
    }
  }

  return "Could not create the site. Try again.";
}
