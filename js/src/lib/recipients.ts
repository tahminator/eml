import type { Address } from "@/lib/types/api";

export function addressLabel(address: Address): string {
  return address.name === "" ? address.email : address.name;
}

function isMine(address: Address, mine: Set<string>): boolean {
  return mine.has(address.email.toLowerCase());
}

function plural(count: number): string {
  return count === 1 ? "1 other" : `${count} others`;
}

export function recipientSummary(to: Address[], cc: Address[], mine: Set<string>): string {
  const everyone = [...to, ...cc];
  const me = everyone.some((address) => isMine(address, mine));
  const others = everyone.filter((address) => !isMine(address, mine));
  const [first] = others;

  if (first === undefined) {
    return me ? "to me" : "to undisclosed recipients";
  }

  if (me) {
    return `to me and ${plural(others.length)}`;
  }

  const rest = others.length - 1;

  return rest === 0 ? `to ${addressLabel(first)}` : `to ${addressLabel(first)} and ${plural(rest)}`;
}

export function senderLabel(from: Address): string {
  return addressLabel(from);
}

export function sentRecipients(to: Address[]): string {
  const [first] = to;

  if (first === undefined) {
    return "To: undisclosed recipients";
  }

  return to.length === 1
    ? `To: ${addressLabel(first)}`
    : `To: ${addressLabel(first)} +${to.length - 1}`;
}

export function formatAddresses(addresses: Address[]): string {
  return addresses
    .map((address) => (address.name === "" ? address.email : `${address.name} <${address.email}>`))
    .join(", ");
}
