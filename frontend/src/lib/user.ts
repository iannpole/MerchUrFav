export const API_URL = process.env.API_URL ?? "http://localhost:8080";

export type User = { email: string; name: string; admin: boolean };

// Returns null when signed out, and also when the backend is unreachable, so admin stays closed.
export async function getUser(cookie: string | null): Promise<User | null> {
  try {
    const res = await fetch(`${API_URL}/api/me`, {
      headers: { cookie: cookie ?? "" },
      cache: "no-store",
    });
    return res.ok ? await res.json() : null;
  } catch {
    return null;
  }
}
