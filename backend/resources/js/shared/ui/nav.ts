import {
    FileText,
    Globe,
    Image,
    KeyRound,
    LayoutDashboard,
    LayoutTemplate,
    Settings,
    Users,
    type LucideIcon,
} from 'lucide-react';

/** One sidebar entry. `soon` means the page does not exist yet. */
export interface NavItem {
    label: string;
    href: string;
    icon: LucideIcon;
    soon?: boolean;
    /** Match the path exactly instead of also matching its children. */
    exact?: boolean;
}

/** Site-scoped navigation: the pages of the current site. */
export const SITE_NAV_ITEMS: NavItem[] = [
    { label: 'Dashboard', href: '/', icon: LayoutDashboard, exact: true },
    { label: 'Pages', href: '/pages', icon: FileText },
    { label: 'Templates', href: '/templates', icon: LayoutTemplate, soon: true },
    { label: 'Media', href: '/media', icon: Image, soon: true },
    { label: 'Tokens', href: '/tokens', icon: KeyRound, soon: true },
];

/** Workspace-wide navigation, independent of the current site. */
export const WORKSPACE_NAV_ITEMS: NavItem[] = [
    { label: 'Sites', href: '/sites', icon: Globe },
    { label: 'Users', href: '/users', icon: Users, soon: true },
];

/** The settings entry lives in the sidebar footer. */
export const SETTINGS_ITEM: NavItem = {
    label: 'Settings',
    href: '/settings',
    icon: Settings,
    soon: true,
};

/** `/` matches only itself; every other route also matches its children. */
export function isActivePath(pathname: string, href: string): boolean {
    return pathname === href || (href !== '/' && pathname.startsWith(`${href}/`));
}

/** A site-scoped href, or the dashboard, which is the admin root. */
export function resolveHref(href: string, basePath: string): string {
    if (href === '/') {
        return '/';
    }

    return `${basePath}${href}`;
}
