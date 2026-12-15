import { PencilIcon, RefreshCwIcon, SettingsIcon } from "lucide-react";
import { Link, useLocation } from "react-router";

import { Button } from "@/components/ui/button";
import { tabTitle } from "@/lib/back-label";
import { useIsScrolled } from "@/lib/hooks/use-is-scrolled";
import { useMailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { useSyncOnOpen } from "@/lib/hooks/use-sync-on-open";
import { composePath } from "@/lib/mail-folders";
import { useIsSyncing, useSync } from "@/lib/queries/sync";
import { cn } from "@/lib/utils";

export function Toolbar() {
  const scrolled = useIsScrolled();
  const location = useLocation();
  const scope = useMailboxScope();
  const sync = useSync();
  const syncing = useIsSyncing();

  useSyncOnOpen(scope.mailboxes.length > 0, () => {
    sync.mutate({ mailboxId: null, quiet: true });
  });

  return (
    <header
      className={cn(
        "sticky top-0 z-20 border-b border-transparent pt-[env(safe-area-inset-top)] transition-[background-color,border-color] duration-250",
        scrolled ? "toolbar-uniform" : null,
      )}
    >
      <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-end px-4">
        <div className="flex items-center rounded-full glass-sm">
          <Button
            variant="ghost"
            size="icon-lg"
            className="text-foreground"
            aria-label="Refresh"
            disabled={scope.mailboxes.length === 0}
            onClick={() => {
              sync.mutate({ mailboxId: scope.mailboxId });
            }}
          >
            <RefreshCwIcon className={syncing ? "animate-spin" : undefined} />
          </Button>
          <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
            <Link to={composePath(scope.mailboxId)} aria-label="Compose">
              <PencilIcon />
            </Link>
          </Button>
          <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
            <Link
              to="/settings"
              state={{ backLabel: tabTitle(location.pathname) }}
              aria-label="Settings"
            >
              <SettingsIcon />
            </Link>
          </Button>
        </div>
      </div>
    </header>
  );
}
