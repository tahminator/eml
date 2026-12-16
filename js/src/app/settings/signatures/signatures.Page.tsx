import { PenLineIcon } from "lucide-react";

import { MailboxSignatureCard } from "@/app/settings/signatures/_components/mailbox-signature-card";
import { DetailPanel } from "@/components/detail-panel";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { DetailListSkeleton } from "@/components/skeletons";
import { greetingFooter } from "@/lib/greetings";
import { useComposeTexts } from "@/lib/hooks/use-compose-texts";
import { useMailboxes } from "@/lib/queries/mailboxes";

function SignaturesContent() {
  const mailboxes = useMailboxes();
  const { getSignature, setSignature, getGreeting, setGreeting } = useComposeTexts();

  if (mailboxes.isPending) {
    return <DetailListSkeleton />;
  }

  if (mailboxes.isError) {
    return (
      <ErrorState
        title="Couldn’t load your mailboxes"
        error={mailboxes.error}
        onRetry={mailboxes.refetch}
      />
    );
  }

  if (mailboxes.data.items.length === 0) {
    return (
      <EmptyState
        icon={<PenLineIcon />}
        title="No mailboxes connected"
        description="Add a mailbox in Settings to set up a greeting or signature."
      />
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <p className="px-4 type-footnote text-muted-foreground">{greetingFooter}</p>
      {mailboxes.data.items.map((mailbox) => {
        const saved = { greeting: getGreeting(mailbox.id), signature: getSignature(mailbox.id) };

        return (
          <MailboxSignatureCard
            key={`${mailbox.id}:${saved.greeting}:${saved.signature}`}
            mailbox={mailbox}
            saved={saved}
            onSave={(next) => {
              setGreeting(mailbox.id, next.greeting);
              setSignature(mailbox.id, next.signature);
            }}
          />
        );
      })}
    </div>
  );
}

export function SignaturesPage() {
  return (
    <DetailPanel title="Greetings & Signatures" backLabel="Settings" backTo="/settings">
      <SignaturesContent />
    </DetailPanel>
  );
}
