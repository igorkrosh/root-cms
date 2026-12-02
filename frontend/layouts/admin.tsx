"use client";

import { Drawer, useOverlayState } from "@heroui/react";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

import { SessionGate } from "@/features/auth";
import { pageIDFromPath, usePage } from "@/features/page";
import {
  SiteSwitcher,
  siteIDFromPath,
  useSite,
  useSites,
} from "@/features/site";
import { PageHeader } from "@/shared/ui/PageHeader";
import { Sidebar, SidebarContent } from "@/shared/ui/Sidebar";

export default function AdminLayout({ children }: { children: ReactNode }) {
  const menu = useOverlayState();
  const pathname = usePathname();

  // The only layer above the header that may use features: it turns the site id
  // in the URL into the name the breadcrumbs show. The query is shared with the
  // site page and the switcher, so it costs no extra request.
  const siteID = siteIDFromPath(pathname);
  const { data: site } = useSite(siteID);

  // Outside a site route the switcher falls back to the first site, so the site
  // menu works from the workspace screens too. The query is shared with the
  // switcher.
  const { data: sites } = useSites();
  const activeSiteID = siteID ?? sites?.items[0]?.id ?? "";

  // The page title is a label the URL cannot provide; the editor shows the same
  // query, so the breadcrumb costs no extra request.
  const pageID = pageIDFromPath(pathname);
  const { data: page } = usePage(siteID ?? "", pageID);

  const labels: Record<string, string> = {};
  if (siteID) {
    labels[`/sites/${siteID}`] = site?.name ?? "Site";
    if (pageID && page?.page.title) {
      labels[`/sites/${siteID}/pages/${pageID}`] = page.page.title;
    }
  }

  const basePath = activeSiteID ? `/sites/${activeSiteID}` : "";

  return (
    <SessionGate>
      <div className="flex min-h-dvh bg-background">
        <Sidebar basePath={basePath} switcher={<SiteSwitcher />} />
        <div className="flex min-w-0 flex-1 flex-col">
          <PageHeader labels={labels} onOpenMenu={menu.open} />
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
                    onNavigate={menu.close}
                    switcher={<SiteSwitcher />}
                  />
                </Drawer.Body>
              </Drawer.Dialog>
            </Drawer.Content>
          </Drawer.Backdrop>
        </Drawer>
      </div>
    </SessionGate>
  );
}
