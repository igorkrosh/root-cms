import { Form } from '@inertiajs/react';
import { Button, Card, Input, Label, TextField } from '@heroui/react';

import Flash from '../../components/Flash';

export default function Login() {
    return (
        <main className="flex min-h-dvh items-center justify-center bg-background p-6">
            <Flash />
            <Card className="w-full max-w-sm gap-6 p-6">
                <Card.Header>
                    <h1 className="text-center text-[28px] font-semibold">Root CMS</h1>
                </Card.Header>
                <Card.Content>
                    <Form action="/login" method="post" className="flex flex-col gap-5">
                        {({ errors, processing }) => (
                            <>
                                <TextField isRequired name="email" type="email">
                                    <Label>Email</Label>
                                    <Input autoComplete="email" autoFocus placeholder="you@example.com" />
                                    {errors.email && <p className="text-sm text-danger">{errors.email}</p>}
                                </TextField>
                                <TextField isRequired name="password" type="password">
                                    <Label>Password</Label>
                                    <Input autoComplete="current-password" placeholder="Your password" />
                                    {errors.password && <p className="text-sm text-danger">{errors.password}</p>}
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
