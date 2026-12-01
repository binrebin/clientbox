import { act, call } from "@/lib/owner";

export const dynamic = "force-dynamic";

export const POST = (request: Request) =>
  act(request, async (form, token) => {
    const id = String(form.get("id") ?? "");
    return /^\d{1,18}$/.test(id) ? call("notifier", `/v1/owner/inbox/${id}/heard`, token, {}) : null;
  });
