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
import { GitBranch, GitCommitHorizontal } from "lucide-react";
import { useState, type FormEvent } from "react";

import { FormError } from "@/shared/ui/FormError";

import { useCreateVersion } from "../hooks";
import type { PageVersion } from "../model";

/**
 * Creates a blank version, or forks the given one. A fork copies the content
 * and leaves the source untouched.
 */
export function CreateVersionButton({
  siteID,
  pageID,
  fromVersion,
  isDisabled = false,
  onCreated,
}: {
  siteID: string;
  pageID: string;
  fromVersion?: PageVersion;
  isDisabled?: boolean;
  onCreated?: (version: PageVersion) => void;
}) {
  const state = useOverlayState();
  const create = useCreateVersion(siteID, pageID);
  const [error, setError] = useState<string | null>(null);
  const fork = fromVersion !== undefined;

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setError(null);

    create.mutate(
      {
        ...(fork ? { from_version_id: fromVersion.id } : {}),
        ...(!fork ? { title: String(data.get("title") ?? "") } : {}),
        name: String(data.get("name") ?? ""),
      },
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
        {fork ? (
          <GitBranch aria-hidden className="size-4" />
        ) : (
          <GitCommitHorizontal aria-hidden className="size-4" />
        )}
        {fork ? "Fork version" : "New version"}
      </Button>

      <Modal.Backdrop isOpen={state.isOpen} onOpenChange={state.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>{fork ? "Fork this version" : "New version"}</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                {fork
                  ? "Copies the content into a new version. The source stays as it is."
                  : "Starts an empty version. Nothing changes on the public page until you publish it."}
              </p>
            </Modal.Header>
            <Modal.Body>
              <Form className="flex flex-col gap-4" onSubmit={handleSubmit}>
                {fork ? null : (
                  <TextField isRequired name="title" variant="secondary">
                    <Label>Title</Label>
                    <Input autoFocus placeholder="About us" />
                  </TextField>
                )}
                <TextField
                  isRequired={!fork}
                  name="name"
                  variant="secondary"
                >
                  <Label>Version name</Label>
                  <Input
                    autoFocus={fork}
                    placeholder={
                      fork ? `Fork of ${fromVersion.name || fromVersion.title}` : "Before the redesign"
                    }
                  />
                </TextField>
                <FormError>{error}</FormError>
                <div className="flex justify-end gap-2">
                  <Button slot="close" type="button" variant="secondary">
                    Cancel
                  </Button>
                  <Button isDisabled={create.isPending} type="submit">
                    {create.isPending
                      ? "Creating…"
                      : fork
                        ? "Fork version"
                        : "Create version"}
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
