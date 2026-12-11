import { usePage } from '@inertiajs/react';
import { Drawer, useOverlayState } from '@heroui/react';
import type { ReactNode } from 'react';

import Flash from '@/components/Flash';
import { pageIDFromPath, pathnameOf, siteIDFromPath, typeIDFromPath } from '@/shared/paths';
import type { Page, PageType, SharedProps } from '@/shared/types';
import PageHeader from '@/shared/ui/PageHeader';
import Sidebar, { SidebarContent } from '@/shared/ui/Sidebar';
import SiteSwitcher from '@/shared/ui/SiteSwitcher';

export default function Admin({ children }: { children: ReactNode }) {
    const page = usePage<SharedProps>();
    const menu = useOverlayState();
    const pathname = pathnameOf(page.url);
    const siteID = siteIDFromPath(pathname);
    const pageID = pageIDFromPath(pathname);
    const typeID = typeIDFromPath(pathname);
    const sites = page.props.panelSites ?? [];

    // Outside a site route the switcher falls back to the first site, so the
    // site menu works from the workspace screens too.
    const activeSiteID = siteID ?? sites[0]?.id ?? '';

    // Labels the URL cannot provide: the site name and the page title. Both
    // come from props the screen already has, so the header costs no request.
    const labels: Record<string, string> = {};
    if (siteID) {
        labels[`/sites/${siteID}`] = sites.find((site) => site.id === siteID)?.name ?? 'Site';
    }
    const current = page.props.page as Page | undefined;
    if (siteID && pageID && current?.title) {
        labels[`/sites/${siteID}/pages/${pageID}`] = current.title;
    }
    const currentType = page.props.type as PageType | undefined;
    if (siteID && typeID && currentType?.name) {
        labels[`/sites/${siteID}/page-types/${typeID}`] = currentType.name;
    }

    const basePath = activeSiteID ? `/sites/${activeSiteID}` : '';

    return (
        <div className="flex min-h-dvh bg-background">
            <Sidebar basePath={basePath} switcher={<SiteSwitcher />} />
            <div className="flex min-w-0 flex-1 flex-col">
                <PageHeader labels={labels} onOpenMenu={() => menu.open()} />
                <main className="w-full flex-1 p-6">{children}</main>
            </div>

            <Drawer state={menu}>
                <Drawer.Backdrop>
                    <Drawer.Content className="w-[300px]" placement="left">
                        <Drawer.Dialog aria-label="Navigation">
                            <Drawer.Header className="flex items-center justify-end px-3 py-2">
                                <Drawer.CloseTrigger />
                            </Drawer.Header>
                            <Drawer.Body className="p-0">
                                <SidebarContent
                                    basePath={basePath}
                                    onNavigate={() => menu.close()}
                                    switcher={<SiteSwitcher />}
                                />
                            </Drawer.Body>
                        </Drawer.Dialog>
                    </Drawer.Content>
                </Drawer.Backdrop>
            </Drawer>

            <Flash />
        </div>
    );
}
