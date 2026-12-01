import { act, call } from "@/lib/owner";

export const dynamic = "force-dynamic";

export const POST = (request: Request) =>
  act(request, async (form, token) => {
    const number = String(form.get("number") ?? "");
    const status = String(form.get("status") ?? "");
    return /^\d{1,12}$/.test(number) ? call("crm", `/v1/owner/tickets/${number}/status`, token, { status }) : null;
  });
