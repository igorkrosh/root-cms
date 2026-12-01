"use client";

import {
  Button,
  Card,
  FieldError,
  Form,
  Input,
  Label,
  TextField,
} from "@heroui/react";
import { useRouter, useSearchParams } from "next/navigation";
import { useState, type FormEvent } from "react";

import { safeNextTarget, useLogin } from "@/features/auth";
import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

export default function Login() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const signIn = useLogin();
  const [error, setError] = useState<string | null>(null);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const data = new FormData(event.currentTarget);
    setError(null);

    signIn.mutate(
      {
        email: String(data.get("email") ?? ""),
        password: String(data.get("password") ?? ""),
      },
      {
        onSuccess: () =>
          router.replace(safeNextTarget(searchParams.get("next"))),
        onError: (cause) => setError(loginErrorMessage(cause)),
      },
    );
  }

  return (
    <Card className="w-full gap-6 p-6">
      <Card.Header>
        <h1 className="text-center text-[28px] font-semibold">Root CMS</h1>
      </Card.Header>
      <Card.Content>
        <Form
          aria-label="Sign in"
          className="flex flex-col gap-5"
          onSubmit={handleSubmit}
          validationBehavior="aria"
        >
          <TextField isRequired name="email" type="email" variant="secondary">
            <Label>Email</Label>
            <Input
              autoComplete="email"
              autoFocus
              placeholder="you@example.com"
            />
            <FieldError />
          </TextField>
          <TextField
            isRequired
            name="password"
            type="password"
            variant="secondary"
          >
            <Label>Password</Label>
            <Input
              autoComplete="current-password"
              placeholder="Your password"
            />
            <FieldError />
          </TextField>
          <FormError>{error}</FormError>
          <Button className="w-full" isDisabled={signIn.isPending} type="submit">
            {signIn.isPending ? "Signing in…" : "Sign in"}
          </Button>
        </Form>
      </Card.Content>
    </Card>
  );
}

function loginErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.status) {
      case 400:
        return "Enter a valid email and password.";
      case 401:
        return "Wrong email or password.";
      case 403:
        return "This account cannot enter the admin panel.";
      case 429:
        return "Too many attempts. Try again later.";
      default:
        return error.message;
    }
  }

  return "The admin panel is unavailable. Try again.";
}
