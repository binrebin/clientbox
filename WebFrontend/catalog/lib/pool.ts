import { usingSampleData } from "./shops";

type Env = Record<string, string | undefined>;

/** Number reservation needs live data and an explicit switch (ADR 0014). */
export const poolEnabled = (env: Env = process.env): boolean =>
  env.CALL_POOL_ENABLED === "true" && !usingSampleData(env);

/**
 * The address to rate-limit by: the last X-Forwarded-For entry, which the proxy
 * in front of this server adds. Without such a proxy a client can forge it.
 */
export const clientAddress = (forwardedFor: string | null): string =>
  forwardedFor?.split(",").at(-1)?.trim() ?? "";
