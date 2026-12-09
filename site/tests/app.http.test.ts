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
    expect(await response.text()).toContain("<title>imagine");
  });

  it("renders the docs on the server", async () => {
    const response = await get(server.url, "/docs");
    expect(response.status).toBe(200);
    const page = await response.text();
    expect(page).toMatch(/<title>[^<]+ · imagine<\/title>/);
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

  it("redirects Accept: text/markdown to the Markdown", async () => {
    const response = await fetch(`${server.url}/docs`, {
      redirect: "manual",
      headers: { accept: "text/markdown" },
    });
    expect(response.status).toBe(307);
    expect(response.headers.get("location")).toMatch(/\/docs\.md$/);
    expect(response.headers.get("vary")).toContain("Accept");
  });
});

describe("search", () => {
  it("answers a query from the docs index", async () => {
    const response = await get(server.url, "/api/search?query=imagine");
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toContain("application/json");
    expect(Array.isArray(await response.json())).toBe(true);
  });
});

describe("install.sh", () => {
  it("serves the installer as short-lived plain text", async () => {
    const response = await get(server.url, "/install.sh");
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toContain("text/plain");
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
});
