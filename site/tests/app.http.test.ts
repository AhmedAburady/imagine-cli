import { afterAll, beforeAll, describe, expect, it } from "vite-plus/test";

import { build, get, type Server, startServer } from "./server";

/**
 * The Worker as it ships, running in workerd, request by request: the
 * landing page and the docs rendered on the server, what AI agents read,
 * the installer, the 404 page, and what may be cached for how long.
 */

let server: Server;

beforeAll(async () => {
  await build();
  server = await startServer();
});

afterAll(() => server?.stop());

describe("pages", () => {
  it("renders the landing page on the server", async () => {
    const response = await get(server.url, "/");
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toContain("text/html");
    const page = await response.text();
    expect(page).toContain("<title>imagine");
    // The install command, as text once its highlighting is taken off.
    expect(textOf(page)).toContain(
      "curl -fsSL https://imagine-cli.com/install.sh | sh",
    );
  });

  it("renders the docs on the server", async () => {
    const response = await get(server.url, "/docs");
    expect(response.status).toBe(200);
    const page = await response.text();
    expect(page).toMatch(/<title>[^<]+ · imagine<\/title>/);
  });

  it("renders nested docs pages on the server", async () => {
    for (const [path, title] of [
      ["/docs/quick-start", "Quick start"],
      ["/docs/commands/describe", "imagine describe"],
      ["/docs/commands/docs", "imagine docs"],
    ]) {
      const response = await get(server.url, path);
      expect(response.status, path).toBe(200);
      expect(response.headers.get("content-type")).toContain("text/html");
      expect(await response.text()).toContain(`<title>${title} · imagine`);
    }
  });

  it("answers an unknown path with the 404 page", async () => {
    const response = await get(server.url, "/no-such-page");
    expect(response.status).toBe(404);
    expect(await response.text()).toContain("Page not found");
  });

  it("answers an unknown docs page with 404", async () => {
    const response = await get(server.url, "/docs/no-such-page");
    expect(response.status).toBe(404);
  });
});

describe("search engines and sharing", () => {
  it("serves a sitemap of the landing page and every docs page", async () => {
    const response = await get(server.url, "/sitemap.xml");
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toContain("application/xml");
    const xml = await response.text();
    expect(xml).toContain("<loc>https://imagine-cli.com/</loc>");
    expect(xml).toContain(
      "<loc>https://imagine-cli.com/docs/quick-start</loc>",
    );
  });

  it("points crawlers at the sitemap", async () => {
    const response = await get(server.url, "/robots.txt");
    expect(response.status).toBe(200);
    expect(await response.text()).toContain(
      "Sitemap: https://imagine-cli.com/sitemap.xml",
    );
  });

  it("gives the landing page its card, canonical and structured data", async () => {
    const page = await (await get(server.url, "/")).text();
    expect(page).toContain(
      '<link rel="canonical" href="https://imagine-cli.com/"/>',
    );
    expect(page).toContain(
      '<meta property="og:image" content="https://imagine-cli.com/og/default.jpg"/>',
    );
    expect(page).toContain('"@type":"SoftwareApplication"');
    expect(page.match(/property="og:image"/g)).toHaveLength(1);
  });

  it("gives a docs page its own title, card and canonical", async () => {
    const page = await (await get(server.url, "/docs/quick-start")).text();
    expect(page).toContain(
      '<link rel="canonical" href="https://imagine-cli.com/docs/quick-start"/>',
    );
    expect(page).toContain(
      '<meta property="og:image" content="https://imagine-cli.com/og/docs.jpg"/>',
    );
    expect(page).toContain('"@type":"TechArticle"');
  });

  it("keeps not found pages out of search results", async () => {
    for (const path of ["/no-such-page", "/docs/no-such-page"]) {
      const page = await (await get(server.url, path)).text();
      expect(page).toContain(
        '<meta name="robots" content="noindex, nofollow"/>',
      );
      expect(page).not.toContain('rel="canonical"');
    }
  });

  it("serves the icons, the manifest and the social cards", async () => {
    for (const path of [
      "/favicon.ico",
      "/icon.svg",
      "/apple-touch-icon.png",
      "/icon-192.png",
      "/icon-512.png",
      "/icon-maskable-512.png",
      "/manifest.webmanifest",
      "/og/default.jpg",
      "/og/docs.jpg",
    ]) {
      expect((await get(server.url, path)).status, path).toBe(200);
    }
  });
});

describe("for AI agents", () => {
  it("serves llms.txt, linking each page's Markdown", async () => {
    const response = await get(server.url, "/llms.txt");
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toContain("text/plain");
    expect(await response.text()).toContain("](/docs.md)");
  });

  it("serves every page in llms-full.txt", async () => {
    const response = await get(server.url, "/llms-full.txt");
    expect(response.status).toBe(200);
    expect(await response.text()).toContain("(/docs)");
  });

  it("serves a page's Markdown at its URL plus .md", async () => {
    const response = await get(server.url, "/docs.md");
    expect(response.status).toBe(200);
    expect(await response.text()).toMatch(/^# /);
  });

  it("serves a nested page's Markdown at its URL plus .md", async () => {
    const response = await get(server.url, "/docs/quick-start.md");
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toContain("text/markdown");
    expect(await response.text()).toMatch(/^# /);
  });

  it("answers Markdown for an unknown page with 404", async () => {
    for (const path of ["/docs/no-such-page.md", "/no-such-page.md"]) {
      const response = await get(server.url, path);
      expect(response.status, path).toBe(404);
    }
  });

  it("redirects Accept: text/markdown to the Markdown", async () => {
    for (const [path, markdown] of [
      ["/docs", "/docs.md"],
      ["/docs/", "/docs.md"],
      ["/docs/quick-start", "/docs/quick-start.md"],
      ["/docs/commands/describe/", "/docs/commands/describe.md"],
    ]) {
      const response = await askForMarkdown(path);
      expect(response.status, path).toBe(307);
      expect(
        new URL(response.headers.get("location") ?? "", server.url).pathname,
      ).toBe(markdown);
      expect(response.headers.get("vary")).toContain("Accept");
    }
  });

  it("says the docs HTML varies by Accept", async () => {
    const response = await get(server.url, "/docs/quick-start");
    expect(response.status).toBe(200);
    expect(response.headers.get("vary")).toContain("Accept");
  });

  it("does not redirect Accept: text/markdown outside the docs", async () => {
    // The landing page has no Markdown: Start answers 406, not a redirect.
    const response = await askForMarkdown("/");
    expect(response.status).not.toBe(307);
    expect(response.headers.get("location")).toBeNull();
  });
});

describe("search", () => {
  it("answers a query with docs pages", async () => {
    const response = await get(server.url, "/api/search?query=batch");
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toContain("application/json");
    const results = (await response.json()) as { url: string }[];
    expect(results.length).toBeGreaterThan(0);
    for (const result of results) expect(result.url).toMatch(/^\/docs(\/|#|$)/);
    expect(results.map((result) => result.url)).toContain(
      "/docs/guides/batch-files",
    );
  });

  it("answers a query nothing matches with no results", async () => {
    const response = await get(server.url, "/api/search?query=zzqxvjw");
    expect(response.status).toBe(200);
    expect(await response.json()).toEqual([]);
  });
});

describe("install.sh", () => {
  it("serves the installer as short-lived plain text", async () => {
    const response = await get(server.url, "/install.sh");
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toBe(
      "text/plain; charset=utf-8",
    );
    expect(response.headers.get("x-content-type-options")).toBe("nosniff");
    expect(response.headers.get("cache-control")).toBe("public, max-age=300");
    const script = await response.text();
    expect(script.startsWith("#!/bin/sh\n")).toBe(true);
    expect(script).toContain("checksums.txt");
  });
});

describe("assets", () => {
  it("lets browsers keep fingerprinted assets forever", async () => {
    const page = await (await get(server.url, "/")).text();
    const asset = /\/assets\/[\w.-]+\.(?:js|css)/.exec(page)?.[0];
    if (!asset) throw new Error("the landing page links no /assets/ file");
    const response = await get(server.url, asset);
    expect(response.status).toBe(200);
    expect(response.headers.get("cache-control")).toBe(
      "public, max-age=31536000, immutable",
    );
  });

  it("serves the landing images without keeping them forever", async () => {
    const page = await (await get(server.url, "/")).text();
    const image = /\/landing\/[\w.-]+\.webp/.exec(page)?.[0];
    if (!image) throw new Error("the landing page shows no /landing/ image");
    const response = await get(server.url, image);
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toBe("image/webp");
    expect(response.headers.get("cache-control") ?? "").not.toContain(
      "immutable",
    );
    expect(response.headers.get("x-content-type-options")).toBe("nosniff");
  });
});

describe("security headers", () => {
  const WORKER = {
    "x-content-type-options": "nosniff",
    "x-frame-options": "DENY",
    "referrer-policy": "strict-origin-when-cross-origin",
    "strict-transport-security": "max-age=31536000; includeSubDomains",
    "content-security-policy":
      "frame-ancestors 'none'; base-uri 'self'; object-src 'none'",
  };

  it("sets them on everything the Worker answers", async () => {
    for (const path of [
      "/",
      "/docs",
      "/docs/quick-start",
      "/docs.md",
      "/llms.txt",
      "/api/search?query=batch",
      "/no-such-page",
    ]) {
      const response = await get(server.url, path);
      for (const [name, value] of Object.entries(WORKER))
        expect(response.headers.get(name), `${name} on ${path}`).toBe(value);
    }
    const redirect = await askForMarkdown("/docs");
    expect(redirect.status).toBe(307);
    for (const [name, value] of Object.entries(WORKER))
      expect(redirect.headers.get(name), `${name} on a redirect`).toBe(value);
  });

  it("sets the basic three on static files", async () => {
    const response = await get(server.url, "/install.sh");
    expect(response.headers.get("x-content-type-options")).toBe("nosniff");
    expect(response.headers.get("x-frame-options")).toBe("DENY");
    expect(response.headers.get("referrer-policy")).toBe(
      "strict-origin-when-cross-origin",
    );
  });
});

/** Fetches a page the way an agent that prefers Markdown does. */
function askForMarkdown(path: string) {
  return fetch(`${server.url}${path}`, {
    redirect: "manual",
    headers: { accept: "text/markdown" },
  });
}

/** A page's text, with its tags taken out. */
function textOf(html: string) {
  return html.replace(/<[^>]*>/g, "").replaceAll("&amp;", "&");
}
