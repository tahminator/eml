import { XIcon } from "lucide-react";
import { useId } from "react";
import type { ReactNode } from "react";

import { Label } from "@/components/ui/label";
import { Popover, PopoverAnchor, PopoverContent } from "@/components/ui/popover";
import { useRecipientInput } from "@/lib/hooks/use-recipient-input";
import { recipientLabel } from "@/lib/recipients";
import type { Recipient } from "@/lib/recipients";
import type { Contact } from "@/lib/types/api";
import { cn } from "@/lib/utils";

interface RecipientChipProps {
  recipient: Recipient;
  onRemove: () => void;
}

function RecipientChip({ recipient, onRemove }: RecipientChipProps) {
  return (
    <li
      className={cn(
        "flex max-w-full items-center gap-0.5 rounded-full py-0.5 pr-0.5 pl-2.5 type-subheadline",
        recipient.valid ? "bg-primary/15 text-primary" : "bg-destructive/15 text-destructive",
      )}
    >
      <span className="truncate">{recipientLabel(recipient)}</span>
      {recipient.valid ? null : <span className="sr-only">(invalid address)</span>}
      <button
        type="button"
        aria-label={`Remove ${recipient.email}`}
        className="flex size-6 shrink-0 items-center justify-center rounded-full outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
        onClick={onRemove}
      >
        <XIcon className="size-3.5" />
      </button>
    </li>
  );
}

interface SuggestionListProps {
  id: string;
  suggestions: Contact[];
  active: number;
  onPick: (contact: Contact) => void;
}

function SuggestionList({ id, suggestions, active, onPick }: SuggestionListProps) {
  return (
    <div id={id} role="listbox" aria-label="Suggestions" className="flex flex-col">
      {suggestions.map((contact, index) => (
        <button
          key={contact.email}
          id={`${id}-${index}`}
          type="button"
          role="option"
          tabIndex={-1}
          aria-selected={index === active}
          className={cn(
            "flex min-h-11 w-full flex-col justify-center rounded-2xl px-3 py-1.5 text-left",
            index === active ? "bg-accent" : null,
          )}
          onMouseDown={(event) => {
            event.preventDefault();
          }}
          onClick={() => {
            onPick(contact);
          }}
        >
          <span className="w-full truncate type-body">
            {contact.name.length > 0 ? contact.name : contact.email}
          </span>
          {contact.name.length > 0 ? (
            <span className="w-full truncate type-footnote text-muted-foreground">
              {contact.email}
            </span>
          ) : null}
        </button>
      ))}
    </div>
  );
}

interface RecipientFieldProps {
  label: string;
  recipients: Recipient[];
  onChange: (next: Recipient[]) => void;
  action?: ReactNode;
}

export function RecipientField({ label, recipients, onChange, action }: RecipientFieldProps) {
  const id = useId();
  const listId = `${id}-list`;
  const input = useRecipientInput(recipients, onChange);

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <Label htmlFor={id}>{label}</Label>
        {action}
      </div>
      <Popover open={input.open}>
        <PopoverAnchor asChild>
          <div className="flex min-h-9 flex-wrap items-center gap-1.5 rounded-xl bg-input px-2 py-1 transition-shadow focus-within:ring-4 focus-within:ring-ring/35">
            {recipients.length === 0 ? null : (
              <ul aria-label={`${label} recipients`} className="contents">
                {recipients.map((recipient, index) => (
                  <RecipientChip
                    key={recipient.email}
                    recipient={recipient}
                    onRemove={() => {
                      input.remove(index);
                    }}
                  />
                ))}
              </ul>
            )}
            <input
              id={id}
              type="email"
              inputMode="email"
              autoComplete="off"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              role="combobox"
              aria-expanded={input.open}
              aria-controls={listId}
              aria-autocomplete="list"
              aria-activedescendant={
                input.open && input.active >= 0 ? `${listId}-${input.active}` : undefined
              }
              value={input.text}
              className="h-7 min-w-24 flex-1 bg-transparent px-1 type-body outline-none"
              onChange={(event) => {
                input.onTextChange(event.target.value);
              }}
              onKeyDown={input.onKeyDown}
              onPaste={input.onPaste}
              onFocus={input.onFocus}
              onBlur={input.onBlur}
            />
          </div>
        </PopoverAnchor>
        <PopoverContent
          align="start"
          className="w-(--radix-popover-trigger-width) gap-0 p-1"
          onOpenAutoFocus={(event) => {
            event.preventDefault();
          }}
          onInteractOutside={(event) => {
            event.preventDefault();
          }}
          onEscapeKeyDown={(event) => {
            event.preventDefault();
          }}
        >
          <SuggestionList
            id={listId}
            suggestions={input.suggestions}
            active={input.active}
            onPick={input.pick}
          />
        </PopoverContent>
      </Popover>
    </div>
  );
}
