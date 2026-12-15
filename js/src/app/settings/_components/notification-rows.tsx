import { toast } from "sonner";

import { ListRow, ListRowLabel } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { errorMessage, retryAfterSeconds } from "@/lib/errors";
import type { PushStatus } from "@/lib/hooks/use-push-status";
import { useTestPushCooldown } from "@/lib/hooks/use-test-push-cooldown";
import { useDisablePush, useEnablePush, useTestPush } from "@/lib/queries/push";

const testCooldownSeconds = 10;

const pushSubtitles: Record<PushStatus, string> = {
  unsupported: "This browser can’t receive push notifications",
  disabled: "Not set up on this server",
  denied: "Blocked in your browser settings",
  off: "Off on this device",
  on: "On for this device",
};

export function pushStatusFooter(status: PushStatus | null): string {
  if (status === "denied") {
    return "Allow notifications for eml in your browser or system settings, then come back.";
  }

  if (status === "unsupported") {
    return "On iPhone and iPad, add eml to your Home Screen to turn on notifications.";
  }

  return "Get a notification when new mail arrives in the mailboxes you choose below.";
}

export function PushSwitchRow({ status }: { status: PushStatus | null }) {
  const enable = useEnablePush();
  const disable = useDisablePush();

  const pending = enable.isPending || disable.isPending;
  const interactive = status === "on" || status === "off";

  const onCheckedChange = (checked: boolean) => {
    const mutation = checked ? enable : disable;

    mutation.mutate(undefined, {
      onError: (error) => {
        toast.error(checked ? "Couldn’t turn on notifications" : "Couldn’t turn them off", {
          description: errorMessage(error),
        });
      },
    });
  };

  return (
    <ListRow>
      <ListRowLabel
        title="Push notifications"
        subtitle={status === null ? "Checking this device…" : pushSubtitles[status]}
      />
      <Switch
        aria-label="Push notifications"
        checked={status === "on"}
        disabled={!interactive || pending}
        onCheckedChange={onCheckedChange}
      />
    </ListRow>
  );
}

export function TestPushRow() {
  const test = useTestPush();
  const cooldown = useTestPushCooldown();

  const waiting = cooldown.seconds > 0;

  const onClick = () => {
    test.mutate(undefined, {
      onSuccess: () => {
        cooldown.start(testCooldownSeconds);
        toast.success("Test notification on its way");
      },
      onError: (error) => {
        const retryAfter = retryAfterSeconds(error);

        if (retryAfter !== null) {
          cooldown.start(retryAfter);
        }

        toast.error("Couldn’t send the test", { description: errorMessage(error) });
      },
    });
  };

  return (
    <ListRow className="p-0">
      <Button
        variant="ghost"
        className="h-13 w-full justify-start rounded-none px-4 font-normal"
        disabled={test.isPending || waiting}
        onClick={onClick}
      >
        {waiting ? `Send another in ${cooldown.seconds}s` : "Send test notification"}
      </Button>
    </ListRow>
  );
}
