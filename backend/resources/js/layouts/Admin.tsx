import { Form, Link, usePage } from '@inertiajs/react';
import { Button } from '@heroui/react';
import { Globe, LayoutDashboard } from 'lucide-react';
import type { ReactNode } from 'react';

import Flash from '../components/Flash';

interface SharedProps {
    [key: string]: unknown;
    auth?: {
        user?: { id: string; email: string };
        permissions?: string[];
    };
}

const navItems = [
    { href: '/', label: 'Dashboard', icon: LayoutDashboard, exact: true },
    { href: '/sites', label: 'Sites', icon: Globe, exact: false },
];

function isActive(pathname: string, href: string, exact: boolean) {
    return pathname === href || (!exact && pathname.startsWith(`${href}/`));
}

export default function Admin({ children }: { children: ReactNode }) {
    const page = usePage<SharedProps>();
    const pathname = page.url.split('?')[0] ?? '/';
    const user = page.props.auth?.user;

    return (
        <div className="flex min-h-dvh bg-background">
            <aside className="flex w-60 shrink-0 flex-col border-r border-border bg-surface">
                <div className="flex h-14 items-center border-b border-border px-4">
                    <Link className="font-semibold tracking-tight" href="/">
                        Root CMS
                    </Link>
                </div>

                <nav className="flex flex-1 flex-col gap-1 p-3">
                    {navItems.map((item) => {
                        const Icon = item.icon;
                        const active = isActive(pathname, item.href, item.exact);

                        return (
                            <Link
                                key={item.href}
                                className={`flex items-center gap-2.5 rounded-md px-3 py-2 text-sm ${
                                    active
                                        ? 'bg-surface-secondary font-medium text-foreground'
                                        : 'text-muted hover:bg-surface-secondary hover:text-foreground'
                                }`}
                                href={item.href}
                            >
                                <Icon aria-hidden className="size-4" />
                                {item.label}
                            </Link>
                        );
                    })}
                </nav>

                <div className="border-t border-border p-3">
                    <p className="truncate px-3 pb-2 text-xs text-muted">{user?.email}</p>
                    <Form action="/logout" method="post">
                        {({ processing }) => (
                            <Button
                                className="w-full justify-start"
                                isDisabled={processing}
                                size="sm"
                                type="submit"
                                variant="tertiary"
                            >
                                Sign out
                            </Button>
                        )}
                    </Form>
                </div>
            </aside>

            <main className="min-w-0 flex-1 p-6">
                <div className="mx-auto w-full max-w-3xl">{children}</div>
            </main>

            <Flash />
        </div>
    );
}
