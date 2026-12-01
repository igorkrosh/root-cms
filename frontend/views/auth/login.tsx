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

export default function Login() {
  return (
    <Card className="w-full gap-6 p-6">
      <Card.Header>
        <h1 className="text-center text-[28px] font-semibold">Root CMS</h1>
      </Card.Header>
      <Card.Content>
        <Form
          aria-label="Sign in"
          className="flex flex-col gap-5"
          onSubmit={(event) => event.preventDefault()}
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
          <Button className="w-full" type="submit">
            Sign in
          </Button>
          <p className="text-center text-xs text-muted" role="status">
            Sign-in will be connected to the API in a later step.
          </p>
        </Form>
      </Card.Content>
    </Card>
  );
}
