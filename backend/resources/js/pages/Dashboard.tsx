import { Card } from '@heroui/react';

export default function Dashboard() {
    return (
        <div className="mx-auto w-full max-w-3xl">
            <Card>
                <Card.Header>
                    <Card.Title>Dashboard</Card.Title>
                    <Card.Description>
                        Choose a site in the switcher, then open Pages to edit its content.
                    </Card.Description>
                </Card.Header>
            </Card>
        </div>
    );
}
