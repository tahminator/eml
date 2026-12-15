import {
  PushSwitchRow,
  TestPushRow,
  pushStatusFooter,
} from "@/app/settings/_components/notification-rows";
import {
  MailboxNotifyRow,
  PreviewsRow,
} from "@/app/settings/_components/notification-setting-rows";
import { ErrorState } from "@/components/error-state";
import { ListRow, ListSection } from "@/components/list-section";
import { LoadingRegion } from "@/components/skeletons";
import { Skeleton } from "@/components/ui/skeleton";
import { usePushStatus } from "@/lib/hooks/use-push-status";
import { useNotificationSettings, useNotifyMailboxes } from "@/lib/queries/notifications";
import { usePushConfig } from "@/lib/queries/push";

const header = "Notifications";

function NotificationSkeleton() {
  return (
    <LoadingRegion label="Loading notifications">
      <ListSection header={header}>
        {["w-40", "w-32", "w-44"].map((width) => (
          <ListRow key={width}>
            <Skeleton className={`h-4 ${width}`} />
          </ListRow>
        ))}
      </ListSection>
    </LoadingRegion>
  );
}

function MailboxNotifyRows() {
  const mailboxes = useNotifyMailboxes();

  if (mailboxes.isPending) {
    return (
      <ListRow>
        <Skeleton className="h-4 w-36" />
      </ListRow>
    );
  }

  if (mailboxes.isError) {
    return (
      <li>
        <ErrorState error={mailboxes.error} onRetry={mailboxes.refetch} />
      </li>
    );
  }

  return mailboxes.items?.map((mailbox) => <MailboxNotifyRow key={mailbox.id} mailbox={mailbox} />);
}

export function NotificationSection() {
  const config = usePushConfig();
  const settings = useNotificationSettings();
  const status = usePushStatus();

  if (config.isPending || settings.isPending) {
    return <NotificationSkeleton />;
  }

  if (config.isError || settings.isError) {
    return (
      <ListSection header={header}>
        <li>
          <ErrorState
            error={config.error ?? settings.error}
            onRetry={() => Promise.all([config.refetch(), settings.refetch()])}
          />
        </li>
      </ListSection>
    );
  }

  return (
    <ListSection header={header} footer={pushStatusFooter(status)}>
      <PushSwitchRow status={status} />
      {status === "on" ? <TestPushRow /> : null}
      <PreviewsRow previews={settings.data.previews} />
      <MailboxNotifyRows />
    </ListSection>
  );
}
