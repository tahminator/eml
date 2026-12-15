import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { NotificationSection } from "@/app/settings/_components/notification-section";
import type { PushStatus } from "@/lib/hooks/use-push-status";

const pushStatus = vi.hoisted(() => {
  const NativeRequest = globalThis.Request;

  vi.stubGlobal(
    "Request",
    class extends NativeRequest {
      constructor(input: RequestInfo | URL, init?: RequestInit) {
        super(typeof input === "string" ? new URL(input, "http://localhost").href : input, init);
      }
    },
  );

  const state = {
    value: "on" as PushStatus | null,
    handler: (_request: Request): Promise<Response> => Promise.reject(new Error("no handler")),
  };

  vi.stubGlobal("fetch", (request: Request) => state.handler(request));

  return state;
});

vi.mock("@/lib/hooks/use-push-status", () => ({ usePushStatus: () => pushStatus.value }));

const mailbox = {
  id: "11111111-1111-1111-1111-111111111111",
  email: "me@example.com",
  displayName: null,
  color: "blue",
  notify: true,
};

interface Server {
  previews: boolean;
  mailboxes: unknown[];
  failSettings: boolean;
  requests: { method: string; path: string; body: unknown }[];
}

let server: Server = { previews: true, mailboxes: [], failSettings: false, requests: [] };

function json(body: unknown, status = 200) {
  return Response.json(body, {
    status,
    headers: { "content-type": status === 200 ? "application/json" : "application/problem+json" },
  });
}

async function handle(request: Request) {
  const { pathname } = new URL(request.url);
  const text = await request.text();

  server.requests.push({
    method: request.method,
    path: pathname,
    body: text === "" ? null : JSON.parse(text),
  });

  if (pathname === "/api/push/config") {
    return json({ enabled: true, publicKey: "key" });
  }

  if (pathname === "/api/notifications/settings") {
    return server.failSettings
      ? json({ status: 500, title: "Boom", detail: "Settings are down" }, 500)
      : json({ previews: server.previews });
  }

  if (pathname === "/api/mailboxes" && request.method === "GET") {
    return json({ items: server.mailboxes, limit: 5 });
  }

  return json({ previews: false, sendAt: "2030-01-01T00:00:00Z" });
}

function renderSection() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

  render(
    <QueryClientProvider client={client}>
      <NotificationSection />
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  pushStatus.value = "on";
  server = { previews: true, mailboxes: [mailbox], failSettings: false, requests: [] };
  pushStatus.handler = handle;
});

afterEach(() => {
  cleanup();
});

describe("NotificationSection", () => {
  it("shows the push switch, test button, previews and a switch per mailbox", async () => {
    renderSection();

    expect(await screen.findByRole("switch", { name: "Push notifications" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Send test notification" })).toBeTruthy();
    expect(screen.getByRole("switch", { name: "Show previews" }).getAttribute("aria-checked")).toBe(
      "true",
    );

    const notify = await screen.findByRole("switch", { name: "Notify for me@example.com" });

    expect(notify.getAttribute("aria-checked")).toBe("true");
  });

  it("hides the mailbox list when there are no mailboxes", async () => {
    server.mailboxes = [];
    renderSection();

    await screen.findByRole("switch", { name: "Show previews" });

    await waitFor(() => {
      expect(server.requests.some((request) => request.path === "/api/mailboxes")).toBe(true);
    });

    expect(screen.queryByRole("switch", { name: /Notify for/u })).toBeNull();
  });

  it("saves previews and the per mailbox switch", async () => {
    const user = userEvent.setup();
    renderSection();

    await user.click(await screen.findByRole("switch", { name: "Show previews" }));
    await user.click(await screen.findByRole("switch", { name: "Notify for me@example.com" }));

    await waitFor(() => {
      expect(server.requests).toContainEqual({
        method: "PUT",
        path: "/api/notifications/settings",
        body: { previews: false },
      });
      expect(server.requests).toContainEqual({
        method: "PATCH",
        path: `/api/mailboxes/${mailbox.id}`,
        body: { notify: false },
      });
    });
  });

  it.each<PushStatus>(["unsupported", "disabled", "denied"])(
    "disables the push switch and hides the test button when %s",
    async (status) => {
      pushStatus.value = status;
      renderSection();

      const toggle = await screen.findByRole("switch", { name: "Push notifications" });

      expect(toggle.hasAttribute("disabled")).toBe(true);
      expect(screen.queryByRole("button", { name: "Send test notification" })).toBeNull();
    },
  );

  it("shows a retryable error when settings fail to load", async () => {
    server.failSettings = true;
    renderSection();

    expect(await screen.findByText("Settings are down")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy();
  });

  it("starts a cooldown after sending a test notification", async () => {
    const user = userEvent.setup();
    renderSection();

    await user.click(await screen.findByRole("button", { name: "Send test notification" }));

    expect(await screen.findByRole("button", { name: /Send another in/u })).toBeTruthy();
  });
});
