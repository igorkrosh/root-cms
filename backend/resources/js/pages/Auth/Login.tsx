import { Form } from '@inertiajs/react';
import { Button, Card, Input, Label, TextField } from '@heroui/react';

import Flash from '@/components/Flash';
import FormError from '@/components/FormError';

export default function Login() {
    return (
        <main className="flex min-h-dvh items-center justify-center bg-background p-6">
            <Flash />
            <Card className="w-full max-w-sm gap-6 p-6">
                <Card.Header>
                    <h1 className="text-center text-[28px] font-semibold">Root CMS</h1>
                </Card.Header>
                <Card.Content>
                    <Form action="/login" className="flex flex-col gap-5" method="post">
                        {({ errors, processing }) => (
                            <>
                                <TextField isRequired name="email" type="email" variant="secondary">
                                    <Label>Email</Label>
                                    <Input autoComplete="email" autoFocus placeholder="you@example.com" />
                                    <FormError>{errors.email}</FormError>
                                </TextField>
                                <TextField isRequired name="password" type="password" variant="secondary">
                                    <Label>Password</Label>
                                    <Input autoComplete="current-password" placeholder="Your password" />
                                    <FormError>{errors.password}</FormError>
                                </TextField>
                                <Button className="w-full" isDisabled={processing} type="submit">
                                    {processing ? 'Signing in…' : 'Sign in'}
                                </Button>
                            </>
                        )}
                    </Form>
                </Card.Content>
            </Card>
        </main>
    );
}
