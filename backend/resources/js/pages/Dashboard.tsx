import { Form } from '@inertiajs/react';
import { Button, Card } from '@heroui/react';

interface Props {
    user: {
        email: string;
    };
}

export default function Dashboard({ user }: Props) {
    return (
        <main className="flex min-h-dvh flex-col items-center justify-center gap-6 bg-background p-6">
            <Card className="w-full max-w-md gap-4 p-6">
                <Card.Header>
                    <Card.Title>Root CMS</Card.Title>
                    <Card.Description>Signed in as {user.email}</Card.Description>
                </Card.Header>
                <Card.Content>
                    <p className="text-sm text-muted">The site list arrives next.</p>
                </Card.Content>
                <Card.Footer>
                    <Form action="/logout" method="post">
                        {({ processing }) => (
                            <Button isDisabled={processing} type="submit" variant="tertiary">
                                Sign out
                            </Button>
                        )}
                    </Form>
                </Card.Footer>
            </Card>
        </main>
    );
}
