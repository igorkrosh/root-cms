import { Card } from '@heroui/react';

export default function Profile() {
    return (
        <div className="mx-auto flex w-full max-w-3xl flex-col gap-8">
            <div className="space-y-2">
                <h1 className="text-3xl font-semibold tracking-tight">Profile</h1>
                <p className="text-muted">Account management is coming later.</p>
            </div>

            <Card>
                <Card.Header>
                    <Card.Title>Soon here</Card.Title>
                    <Card.Description>Password change, email and personal admin settings.</Card.Description>
                </Card.Header>
            </Card>
        </div>
    );
}
