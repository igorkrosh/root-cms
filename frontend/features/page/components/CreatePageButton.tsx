"use client";

import {
  Button,
  Form,
  Input,
  Label,
  ListBox,
  Modal,
  Select,
  TextField,
  useOverlayState,
} from "@heroui/react";
import { Plus } from "lucide-react";
import { useState, type FormEvent } from "react";

import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

import { useCreatePage } from "../hooks";
import type { PageDetail } from "../model";

/** The minimum a template option needs; the pages view passes the list. */
export type TemplateOption = {
  id: string;
  name: string;
};

/** Creates a draft page with its first version and opens it. */
export function CreatePageButton({
  siteID,
  templates = [],
  onCreated,
}: {
  siteID: string;
  templates?: TemplateOption[];
  onCreated?: (detail: PageDetail) => void;
}) {
  const state = useOverlayState();
  const create = useCreatePage(siteID);
  const [error, setError] = useState<string | null>(null);
  const [templateID, setTemplateID] = useState<string | null>(null);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const data = new FormData(event.currentTarget);
    setError(null);

    create.mutate(
      {
        path: String(data.get("path") ?? ""),
        title: String(data.get("title") ?? ""),
        template_id: templateID,
      },
      {
        onSuccess: (detail) => {
          state.close();
          onCreated?.(detail);
        },
        onError: (cause) => setError(createPageError(cause)),
      },
    );
  }

  return (
    <>
      <Button onPress={state.open}>
        <Plus aria-hidden className="size-4" />
        New page
      </Button>

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>New page</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                The page starts as a draft. A template fixes its block structure;
                without one the page is free-form.
              </p>
            </Modal.Header>
            <Modal.Body>
              <Form className="flex flex-col gap-4" onSubmit={handleSubmit}>
                <TextField defaultValue="/" isRequired name="path" variant="secondary">
                  <Label>Path</Label>
                  <Input autoFocus placeholder="/about" />
                </TextField>
                <TextField isRequired name="title" variant="secondary">
                  <Label>Title</Label>
                  <Input placeholder="About us" />
                </TextField>
                <Select
                  placeholder="Free structure"
                  selectedKey={templateID ?? "none"}
                  variant="secondary"
                  onSelectionChange={(key) => {
                    if (key === null) {
                      return;
                    }
                    setTemplateID(String(key) === "none" ? null : String(key));
                  }}
                >
                  <Label>Template</Label>
                  <Select.Trigger>
                    <Select.Value />
                    <Select.Indicator />
                  </Select.Trigger>
                  <Select.Popover>
                    <ListBox>
                      <ListBox.Item id="none" textValue="Free structure">
                        Free structure
                        <ListBox.ItemIndicator />
                      </ListBox.Item>
                      {templates.map((template) => (
                        <ListBox.Item
                          key={template.id}
                          id={template.id}
                          textValue={template.name}
                        >
                          {template.name}
                          <ListBox.ItemIndicator />
                        </ListBox.Item>
                      ))}
                    </ListBox>
                  </Select.Popover>
                </Select>
                <FormError>{error}</FormError>
                <div className="flex justify-end gap-2">
                  <Button slot="close" type="button" variant="secondary">
                    Cancel
                  </Button>
                  <Button isDisabled={create.isPending} type="submit">
                    {create.isPending ? "Creating…" : "Create page"}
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

function createPageError(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case "path_taken":
        return "A page with this path already exists.";
      case "invalid_template":
        return "The page template does not exist in this site.";
      case "invalid_request":
        return "Check the path and the title.";
      case "forbidden":
        return "You do not have permission to create pages.";
      default:
        return error.message;
    }
  }

  return "Could not create the page. Try again.";
}
