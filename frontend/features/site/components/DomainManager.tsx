"use client";

import { Button, Card, Form, Input, Label, TextField } from "@heroui/react";
import { Trash2 } from "lucide-react";
import { useState, type FormEvent } from "react";

import { FormError } from "@/shared/ui/FormError";

import { siteErrorMessage } from "../errors";
import { useAddDomain, useRemoveDomain, useSiteDomains } from "../hooks";
import type { Site } from "../model";

/** The domains of a site: list, add, remove. The oldest one is primary. */
export function DomainManager({
  site,
  canManage,
}: {
  site: Site;
  canManage: boolean;
}) {
  const { data, error, isPending } = useSiteDomains(site.id);
  const add = useAddDomain(site.id);
  const remove = useRemoveDomain(site.id);

  const [host, setHost] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [removeError, setRemoveError] = useState<string | null>(null);

  const domains = data?.items ?? [];

  function handleAdd(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setFormError(null);

    add.mutate(
      { host },
      {
        onSuccess: () => setHost(""),
        onError: (cause) =>
          setFormError(
            siteErrorMessage(cause, "Could not add the domain. Try again."),
          ),
      },
    );
  }

  function handleRemove(value: string) {
    setRemoveError(null);

    remove.mutate(value, {
      onError: (cause) =>
        setRemoveError(
          siteErrorMessage(cause, "Could not remove the domain. Try again."),
        ),
    });
  }

  return (
    <Card>
      <Card.Header>
        <Card.Title>Domains</Card.Title>
        <Card.Description>
          The oldest domain is the primary one; it is the address the site opens
          on.
        </Card.Description>
      </Card.Header>

      <Card.Content className="flex flex-col gap-4">
        {isPending ? (
          <p className="text-sm text-muted" role="status">
            Loading…
          </p>
        ) : null}
        {error ? (
          <FormError>Could not load the domains. Try again.</FormError>
        ) : null}

        <ul className="flex flex-col divide-y divide-border">
          {domains.map((domain) => (
            <li key={domain.host} className="flex items-center gap-3 py-2">
              <span className="min-w-0 flex-1 truncate text-sm text-foreground">
                {domain.host}
              </span>
              {domain.host === site.host ? (
                <span className="rounded-full bg-accent-soft px-2 py-0.5 text-xs font-medium text-accent-soft-foreground">
                  Primary
                </span>
              ) : null}
              {canManage && domains.length > 1 ? (
                <Button
                  isDisabled={remove.isPending}
                  isIconOnly
                  aria-label={`Remove ${domain.host}`}
                  className="text-danger"
                  size="sm"
                  variant="ghost"
                  onPress={() => handleRemove(domain.host)}
                >
                  <Trash2 aria-hidden className="size-4" />
                </Button>
              ) : null}
            </li>
          ))}
        </ul>

        <FormError>{removeError}</FormError>

        {canManage ? (
          <Form
            className="flex flex-col gap-3 sm:flex-row sm:items-end"
            onSubmit={handleAdd}
          >
            <TextField
              className="flex-1"
              isRequired
              value={host}
              variant="secondary"
              onChange={setHost}
            >
              <Label>Add domain</Label>
              <Input placeholder="blog.example.com" />
            </TextField>
            <Button
              isDisabled={add.isPending || host.trim() === ""}
              type="submit"
            >
              {add.isPending ? "Adding…" : "Add"}
            </Button>
          </Form>
        ) : null}

        <FormError>{formError}</FormError>
      </Card.Content>
    </Card>
  );
}
