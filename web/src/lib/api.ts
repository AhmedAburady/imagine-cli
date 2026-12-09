// The Go server that opened this page answers /api, and only for the
// session token it put in the URL fragment. The fragment never reaches a
// server or a Referer; it is read once and cleared from the address bar,
// and kept in sessionStorage so a reload still has it. That storage is per
// tab and per origin, and each session serves on its own port, so the
// token goes away with the tab and no other session sees it.

const storageKey = "imagine-token";
let token = "";

if (typeof window !== "undefined") {
  const params = new URLSearchParams(window.location.hash.slice(1));
  token = params.get("token") ?? sessionStorage.getItem(storageKey) ?? "";
  if (params.has("token")) {
    sessionStorage.setItem(storageKey, token);
    history.replaceState(
      history.state,
      "",
      window.location.pathname + window.location.search,
    );
  }
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

async function call(path: string, init?: RequestInit): Promise<Response> {
  const headers = new Headers(init?.headers);
  headers.set("Authorization", `Bearer ${token}`);
  const res = await fetch(`/api${path}`, { ...init, headers });
  if (!res.ok) {
    let message = res.statusText;
    try {
      const body = (await res.json()) as { error?: string };
      if (body.error) message = body.error;
    } catch {
      // not JSON: keep the status text
    }
    throw new ApiError(message, res.status);
  }
  return res;
}

export async function getJSON<T>(path: string): Promise<T> {
  return (await call(path)).json() as Promise<T>;
}

export async function getBlob(path: string): Promise<Blob> {
  return (await call(path)).blob();
}

export async function post(path: string, body?: BodyInit): Promise<Response> {
  return call(path, { method: "POST", body });
}

// beacon posts while the page unloads: keepalive lets the request outlive
// the page, and unlike sendBeacon it can carry the bearer header.
export function beacon(path: string): void {
  void fetch(`/api${path}`, {
    method: "POST",
    keepalive: true,
    headers: { Authorization: `Bearer ${token}` },
  }).catch(() => {});
}
