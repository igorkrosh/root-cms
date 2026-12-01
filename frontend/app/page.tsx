import { Card } from "@heroui/react";

export default function Home() {
  return (
    <main className="flex min-h-dvh items-center justify-center bg-background p-6">
      <Card className="w-full max-w-md">
        <Card.Header>
          <Card.Title>Root CMS</Card.Title>
          <Card.Description>
            The admin panel is under construction. Sites, pages and the block
            editor are next.
          </Card.Description>
        </Card.Header>
      </Card>
    </main>
  );
}
