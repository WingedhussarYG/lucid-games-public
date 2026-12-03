import { headers } from "next/headers";

// The local runtime (portable server, desktop launcher or browser bridge)
// supplies exactly one offline player per mode through these request headers.
// There is no sign-in service in the public edition.
export type Player = {
  userId: string;
  displayName: string;
  email: string;
  fullName: string | null;
};

const IDENTITY = "x-lucid-player-";

export async function getPlayer(): Promise<Player | null> {
  const requestHeaders = await headers();
  const userId = requestHeaders.get(IDENTITY + "id");
  const email = requestHeaders.get(IDENTITY + "email");
  if (!userId || !email) return null;
  const encodedFullName = requestHeaders.get(IDENTITY + "full-name");
  const fullName =
    encodedFullName &&
    requestHeaders.get(IDENTITY + "full-name-encoding") === "percent-encoded-utf-8"
      ? safeDecodeURIComponent(encodedFullName)
      : null;
  return {
    userId,
    displayName: fullName ?? email,
    email,
    fullName,
  };
}

/** Same-origin path that reopens the game; used where hosted builds once linked to a sign-in page. */
export function entryPath(returnTo = "/"): string {
  if (!returnTo.startsWith("/") || returnTo.startsWith("//")) return "/";
  try {
    const url = new URL(returnTo, "https://app.local");
    return url.origin === "https://app.local" ? url.pathname + url.search + url.hash : "/";
  } catch {
    return "/";
  }
}

function safeDecodeURIComponent(value: string): string | null {
  try {
    return decodeURIComponent(value);
  } catch {
    return null;
  }
}
