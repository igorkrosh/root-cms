import { Link } from '@inertiajs/react';
import { Card } from '@heroui/react';

interface Props {
    user: {
        email: string;
    };
}

export default function Dashboard({ user }: Props) {
    return (
        <div className="flex flex-col gap-6">
            <div className="space-y-1">
                <h1 className="text-2xl font-semibold tracking-tight">Dashboard</h1>
                <p className="text-sm text-muted">Signed in as {user.email}</p>
            </div>

            <Link className="block" href="/sites">
                <Card className="transition-colors hover:bg-surface-secondary">
                    <Card.Header>
                        <Card.Title>Sites</Card.Title>
                        <Card.Description>Every site has its own pages, media and domains.</Card.Description>
                    </Card.Header>
                </Card>
            </Link>
        </div>
    );
}
