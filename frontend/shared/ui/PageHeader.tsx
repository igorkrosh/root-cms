"use client";

import { Breadcrumbs, Button } from "@heroui/react";
import { Menu } from "lucide-react";
import { usePathname } from "next/navigation";

import { breadcrumbsFor } from "./breadcrumbs";

/** The content header: the mobile menu and the breadcrumbs of the location. */
export function PageHeader({
  onOpenMenu,
  labels,
}: {
  onOpenMenu: () => void;
  labels?: Record<string, string>;
}) {
  const pathname = usePathname();
  const crumbs = breadcrumbsFor(pathname, labels);

  return (
    <header className="sticky top-0 z-20 flex h-14 shrink-0 items-center gap-3 border-b border-border bg-background/95 px-4 backdrop-blur md:px-6">
      <Button
        aria-label="Open menu"
        className="shrink-0 md:hidden"
        onPress={onOpenMenu}
        size="sm"
        variant="secondary"
      >
        <Menu aria-hidden className="size-5" />
      </Button>
      <Breadcrumbs className="min-w-0">
        {crumbs.map((crumb) => (
          <Breadcrumbs.Item
            key={crumb.href ?? crumb.label}
            className={
              crumb.href ? "text-muted" : "font-medium text-foreground"
            }
            href={crumb.href}
          >
            {crumb.label}
          </Breadcrumbs.Item>
        ))}
      </Breadcrumbs>
    </header>
  );
}
