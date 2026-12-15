import type { DraftFields } from "@/app/compose/_hooks/draft-fields";
import { MailboxDot } from "@/components/mailbox-dot";
import { RecipientField } from "@/components/recipient-field";
import { SelectField } from "@/components/select-field";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { SelectItem } from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { useMailboxes } from "@/lib/queries/mailboxes";

interface ComposeFieldsProps {
  fields: DraftFields;
  seed: number;
  ccOpen: boolean;
  onToggleCc: () => void;
  onChange: (patch: Partial<DraftFields>) => void;
}

function FromField({
  mailboxId,
  seed,
  onChange,
}: {
  mailboxId: string;
  seed: number;
  onChange: (mailboxId: string) => void;
}) {
  const mailboxes = useMailboxes();

  if (mailboxes.isPending) {
    return <Skeleton className="h-14 w-full" />;
  }

  return (
    <SelectField
      key={`${seed}-${mailboxId}`}
      label="From"
      name="from"
      defaultValue={mailboxId}
      onValueChange={onChange}
    >
      {(mailboxes.data?.items ?? []).map((mailbox) => (
        <SelectItem key={mailbox.id} value={mailbox.id}>
          <MailboxDot color={mailbox.color} />
          {mailbox.email}
        </SelectItem>
      ))}
    </SelectField>
  );
}

export function ComposeFields({ fields, seed, ccOpen, onToggleCc, onChange }: ComposeFieldsProps) {
  return (
    <div className="flex flex-col gap-4">
      <FromField
        mailboxId={fields.mailboxId}
        seed={seed}
        onChange={(mailboxId) => {
          onChange({ mailboxId });
        }}
      />
      <RecipientField
        label="To"
        recipients={fields.to}
        onChange={(to) => {
          onChange({ to });
        }}
        action={
          ccOpen ? null : (
            <Button variant="ghost" size="sm" onClick={onToggleCc}>
              Cc/Bcc
            </Button>
          )
        }
      />
      {ccOpen ? (
        <>
          <RecipientField
            label="Cc"
            recipients={fields.cc}
            onChange={(cc) => {
              onChange({ cc });
            }}
          />
          <RecipientField
            label="Bcc"
            recipients={fields.bcc}
            onChange={(bcc) => {
              onChange({ bcc });
            }}
          />
        </>
      ) : null}
      <TextField
        label="Subject"
        value={fields.subject}
        autoCapitalize="sentences"
        onChange={(event) => {
          onChange({ subject: event.target.value });
        }}
      />
    </div>
  );
}
