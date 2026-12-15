import { useMutation, useQueryClient } from "@tanstack/react-query";

import { $api, fetchClient } from "@/lib/api/client";
import { ProblemError } from "@/lib/errors";
import { useMailboxes } from "@/lib/queries/mailboxes";
import type { NotifyMailbox, UpdateMailboxBody } from "@/lib/types/api";

export function useNotificationSettings() {
  return $api.useQuery("get", "/api/notifications/settings");
}

export function useUpdateNotificationSettings() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/notifications/settings", {
    onSuccess: (data) => {
      queryClient.setQueryData(["get", "/api/notifications/settings"], data);
    },
  });
}

export function useNotifyMailboxes() {
  const mailboxes = useMailboxes();

  const items: NotifyMailbox[] | undefined = mailboxes.data?.items.map((mailbox) => ({
    ...mailbox,
    notify: Reflect.get(mailbox, "notify") === true,
  }));

  return { ...mailboxes, items };
}

export function useSetMailboxNotify() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ mailbox, notify }: { mailbox: NotifyMailbox; notify: boolean }) => {
      const body: UpdateMailboxBody = { notify };

      const { error } = await fetchClient.request("patch", "/api/mailboxes/{mailboxId}", {
        params: { path: { mailboxId: mailbox.id } },
        body,
      });

      if (error !== undefined) {
        throw new ProblemError(error, null);
      }
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["get", "/api/mailboxes"] }),
  });
}
