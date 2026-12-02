"use client";

import { Button, Popover, ToggleButton, ToggleButtonGroup } from "@heroui/react";
import { LogOut, Monitor, Moon, Sun, User as UserIcon } from "lucide-react";
import { useTheme } from "next-themes";
import Link from "next/link";
import { useRouter } from "next/navigation";

import { PERMISSION_ADMIN_ACCESS, useLogout, useSession } from "@/features/auth";

import { initial } from "./initial";

const ROLE_LABELS: Record<string, string> = {
  admin: "Administrator",
  member: "Member",
};

const THEME_OPTIONS = [
  { id: "light", label: "Light", icon: Sun },
  { id: "dark", label: "Dark", icon: Moon },
  { id: "system", label: "System", icon: Monitor },
] as const;

/** The account block of the sidebar footer: profile, theme, sign out. */
export function UserMenu() {
  const router = useRouter();
  const signOut = useLogout();
  const { data } = useSession();
  const { theme, setTheme } = useTheme();

  const email = data?.user.email ?? "";
  const role = data?.permissions.includes(PERMISSION_ADMIN_ACCESS)
    ? "admin"
    : "member";

  function handleThemeChange(keys: Set<React.Key>) {
    const [next] = [...keys];
    if (typeof next === "string") {
      setTheme(next);
    }
  }

  function handleLogout() {
    signOut.mutate(undefined, {
      onSuccess: () => {
        router.replace("/login");
        router.refresh();
      },
    });
  }

  return (
    <Popover>
      <Popover.Trigger
        aria-label="User menu"
        className="flex w-full items-center gap-2 rounded-2xl px-2 py-1.5 text-left hover:bg-default"
      >
        <span
          aria-hidden
          className="flex size-8 shrink-0 items-center justify-center rounded-full bg-default text-xs font-semibold text-foreground"
        >
          {initial(email)}
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm text-foreground" title={email}>
            {email}
          </span>
          <span className="block text-xs text-muted">
            {ROLE_LABELS[role] ?? role}
          </span>
        </span>
      </Popover.Trigger>

      <Popover.Content className="w-64" placement="top start">
        <Popover.Dialog className="flex flex-col gap-1 p-2">
          <Link
            className="flex items-center gap-3 rounded-xl px-3 py-2 text-sm hover:bg-default"
            href="/profile"
          >
            <UserIcon aria-hidden className="size-4 text-muted" />
            <span className="flex-1">Profile</span>
            <span className="text-xs text-muted">Soon</span>
          </Link>

          <div className="flex min-h-9 items-center justify-between gap-2 px-3">
            <span className="flex items-center gap-3 text-sm text-foreground">
              <Monitor aria-hidden className="size-4 shrink-0 text-muted" />
              Theme
            </span>
            <ToggleButtonGroup
              disallowEmptySelection
              className="shrink-0"
              selectedKeys={[theme ?? "light"]}
              selectionMode="single"
              size="sm"
              onSelectionChange={handleThemeChange}
            >
              {THEME_OPTIONS.map((option, index) => {
                const ThemeIcon = option.icon;
                return (
                  <ToggleButton
                    isIconOnly
                    aria-label={option.label}
                    key={option.id}
                    id={option.id}
                  >
                    {index > 0 ? <ToggleButtonGroup.Separator /> : null}
                    <ThemeIcon aria-hidden className="size-4" />
                  </ToggleButton>
                );
              })}
            </ToggleButtonGroup>
          </div>

          <div className="my-1 border-t border-border" />

          <Button
            className="min-h-9 justify-start gap-3 rounded-xl px-3 py-1.5 text-sm font-normal text-foreground hover:bg-danger/10 hover:text-danger"
            fullWidth
            isPending={signOut.isPending}
            variant="ghost"
            onPress={handleLogout}
          >
            <LogOut aria-hidden className="size-4" />
            Sign out
          </Button>
        </Popover.Dialog>
      </Popover.Content>
    </Popover>
  );
}
