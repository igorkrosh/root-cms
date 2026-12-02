"use client";

import { Drawer, useOverlayState } from "@heroui/react";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

import { SessionGate } from "@/features/auth";
import { SiteSwitcher, siteIDFromPath, useSite } from "@/features/site";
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
  const labels = siteID
    ? { [`/sites/${siteID}`]: site?.name ?? "Site" }
    : undefined;

  return (
    <SessionGate>
      <div className="flex min-h-dvh bg-background">
        <Sidebar switcher={<SiteSwitcher />} />
        <div className="flex min-w-0 flex-1 flex-col">
          <PageHeader labels={labels} onOpenMenu={menu.open} />
          <main className="mx-auto w-full max-w-5xl flex-1 p-6">{children}</main>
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
