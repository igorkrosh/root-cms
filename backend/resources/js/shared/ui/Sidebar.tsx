import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pathnameOf } from '../paths';
import type { SharedProps } from '../types';
import { isActivePath, resolveHref, SETTINGS_ITEM, SITE_NAV_ITEMS, WORKSPACE_NAV_ITEMS, type NavItem } from './nav';
import UserMenu from './UserMenu';

function NavList({
    items,
    onNavigate,
    basePath = '',
}: {
    items: NavItem[];
    onNavigate?: () => void;
    basePath?: string;
}) {
    const { url, props } = usePage<SharedProps>();
    const pathname = pathnameOf(url);
    const permissions = props.auth?.permissions ?? [];

    return (
        <ul className="flex flex-col gap-1">
            {items
                .filter((item) => !item.permission || permissions.includes(item.permission))
                .map((item) => {
                    const Icon = item.icon;

                    if (item.soon) {
                        return (
                            <li key={item.label}>
                                <span
                                    aria-disabled="true"
                                    className="flex cursor-not-allowed items-center gap-3 rounded-lg px-3 py-2 text-sm text-muted/70"
                                >
                                    <Icon aria-hidden className="size-[18px] shrink-0" />
                                    <span className="flex-1">{item.label}</span>
                                    <span className="text-xs text-muted">Soon</span>
                                </span>
                            </li>
                        );
                    }

                    const href = resolveHref(item.href, basePath);
                    const active = item.exact ? pathname === href : isActivePath(pathname, href);

                    return (
                        <li key={item.label}>
                            <Link
                                aria-current={active ? 'page' : undefined}
                                className={
                                    active
                                        ? 'flex items-center gap-3 rounded-lg bg-surface-secondary px-3 py-2 text-sm font-medium text-surface-secondary-foreground'
                                        : 'flex items-center gap-3 rounded-lg px-3 py-2 text-sm text-muted transition-colors hover:bg-surface-secondary hover:text-foreground'
                                }
                                href={href}
                                onClick={onNavigate}
                            >
                                <Icon aria-hidden className="size-[18px] shrink-0" />
                                {item.label}
                            </Link>
                        </li>
                    );
                })}
        </ul>
    );
}

/** The sidebar body; also rendered inside the mobile drawer. */
export function SidebarContent({
    onNavigate,
    switcher,
    basePath = '',
}: {
    onNavigate?: () => void;
    switcher?: ReactNode;
    basePath?: string;
}) {
    return (
        <div className="flex h-full min-h-0 flex-col bg-surface">
            <div className="p-2">{switcher}</div>

            <nav aria-label="Admin" className="flex-1 overflow-y-auto px-2 pb-3">
                <p className="px-3 pb-3 pt-3 text-xs font-medium text-muted">Navigation</p>
                {basePath ? (
                    <NavList basePath={basePath} items={SITE_NAV_ITEMS} onNavigate={onNavigate} />
                ) : (
                    <NavList items={SITE_NAV_ITEMS.slice(0, 1)} onNavigate={onNavigate} />
                )}
                <NavList items={WORKSPACE_NAV_ITEMS} onNavigate={onNavigate} />
            </nav>

            <div className="p-2">
                <NavList basePath={basePath} items={[SETTINGS_ITEM]} onNavigate={onNavigate} />
                <UserMenu />
            </div>
        </div>
    );
}

/** The desktop sidebar; on narrow screens it moves into a drawer. */
export default function Sidebar({ switcher, basePath = '' }: { switcher?: ReactNode; basePath?: string }) {
    return (
        <aside className="sticky top-0 hidden h-dvh w-[300px] shrink-0 border-r border-border md:block">
            <SidebarContent basePath={basePath} switcher={switcher} />
        </aside>
    );
}
