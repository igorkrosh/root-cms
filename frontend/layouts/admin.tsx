"use client";

import { Button, Drawer, useOverlayState } from "@heroui/react";
import { Menu } from "lucide-react";
import type { ReactNode } from "react";

import { SessionGate } from "@/features/auth";
import { Sidebar, SidebarContent } from "@/shared/ui/Sidebar";

export default function AdminLayout({ children }: { children: ReactNode }) {
  const menu = useOverlayState();

  return (
    <SessionGate>
      <div className="flex min-h-dvh bg-background">
        <Sidebar />
        <div className="flex min-w-0 flex-1 flex-col">
          <header className="flex items-center gap-3 border-b border-border px-4 py-3 md:hidden">
            <Button
              aria-label="Open menu"
              onPress={menu.open}
              size="sm"
              variant="secondary"
            >
              <Menu aria-hidden className="size-5" />
            </Button>
            <span className="font-semibold tracking-tight">Root CMS</span>
          </header>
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
                  <SidebarContent onNavigate={menu.close} />
                </Drawer.Body>
              </Drawer.Dialog>
            </Drawer.Content>
          </Drawer.Backdrop>
        </Drawer>
      </div>
    </SessionGate>
  );
}
