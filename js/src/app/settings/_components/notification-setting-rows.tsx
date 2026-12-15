import { toast } from "sonner";

import { ListRow, ListRowLabel } from "@/components/list-section";
import { MailboxDot } from "@/components/mailbox-dot";
import { Switch } from "@/components/ui/switch";
import { errorMessage } from "@/lib/errors";
import { mailboxTitle } from "@/lib/mailbox-links";
import { useSetMailboxNotify, useUpdateNotificationSettings } from "@/lib/queries/notifications";
import type { NotifyMailbox } from "@/lib/types/api";

export function PreviewsRow({ previews }: { previews: boolean }) {
  const update = useUpdateNotificationSettings();

  return (
    <ListRow>
      <ListRowLabel title="Show previews" subtitle="Include the sender and subject" />
      <Switch
        aria-label="Show previews"
        checked={update.isPending ? update.variables.body.previews : previews}
        disabled={update.isPending}
        onCheckedChange={(checked) => {
          update.mutate(
            { body: { previews: checked } },
            {
              onError: (error) => {
                toast.error("Couldn’t save the setting", { description: errorMessage(error) });
              },
            },
          );
        }}
      />
    </ListRow>
  );
}

export function MailboxNotifyRow({ mailbox }: { mailbox: NotifyMailbox }) {
  const setNotify = useSetMailboxNotify();

  return (
    <ListRow className="not-first:before:left-11">
      <span className="flex w-4 shrink-0 justify-center">
        <MailboxDot color={mailbox.color} />
      </span>
      <ListRowLabel
        title={mailboxTitle(mailbox)}
        subtitle={mailbox.displayName === null ? undefined : mailbox.email}
      />
      <Switch
        aria-label={`Notify for ${mailboxTitle(mailbox)}`}
        checked={setNotify.isPending ? setNotify.variables.notify : mailbox.notify}
        disabled={setNotify.isPending}
        onCheckedChange={(checked) => {
          setNotify.mutate(
            { mailbox, notify: checked },
            {
              onError: (error) => {
                toast.error("Couldn’t save the setting", { description: errorMessage(error) });
              },
            },
          );
        }}
      />
    </ListRow>
  );
}
