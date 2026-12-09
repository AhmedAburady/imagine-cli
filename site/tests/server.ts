import { type ChildProcess, spawn } from "node:child_process";
import { once } from "node:events";
import { createServer } from "node:net";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

/**
 * Builds the Worker the way `cf deploy` does, and runs that build in workerd
 * with `vp preview`, the Cloudflare Vite plugin's preview of Build Output:
 * the same Worker and static assets that ship, called the way a browser does.
 */

export const APP_DIR = fileURLToPath(new URL("..", import.meta.url));
const VP = join(APP_DIR, "node_modules/.bin/vp");

/**
 * The environment for the build and the preview: this one, without Vitest's
 * own variables, which would make vite.config.ts leave Cloudflare out.
 */
const ENV = {
  ...Object.fromEntries(
    Object.entries(process.env).filter(([key]) => !key.startsWith("VITEST")),
  ),
  NODE_ENV: "production",
};

/** Builds .cloudflare/output/v0 for production. */
export async function build() {
  const child = spawn(VP, ["build"], {
    cwd: APP_DIR,
    env: ENV,
    stdio: ["ignore", "pipe", "pipe"],
  });
  const output = collect(child);
  const [code] = await once(child, "exit");
  if (code !== 0) throw new Error(`vp build failed:\n${output()}`);
}

function collect(child: ChildProcess) {
  let output = "";
  child.stdout?.on("data", (chunk) => (output += chunk));
  child.stderr?.on("data", (chunk) => (output += chunk));
  return () => output;
}

/** A port nothing is listening on, from the system. */
async function freePort() {
  const server = createServer();
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  const address = server.address();
  server.close();
  await once(server, "close");
  if (!address || typeof address === "string") throw new Error("no port");
  return address.port;
}

export type Server = {
  url: string;
  log: () => string;
  stop: () => Promise<void>;
};

/** Starts the built Worker in workerd and waits until it answers. */
export async function startServer(): Promise<Server> {
  // Another process can take the free port before preview binds it; then
  // preview exits saying so, and a new port is tried.
  for (let attempt = 1; ; attempt++) {
    try {
      return await startOnce(await freePort());
    } catch (error) {
      if (!(error instanceof PortTakenError) || attempt >= 5) throw error;
    }
  }
}

class PortTakenError extends Error {}

const PORT_TAKEN = /EADDRINUSE|already in use/i;

async function startOnce(port: number): Promise<Server> {
  const child = spawn(
    VP,
    ["preview", "--host", "127.0.0.1", "--port", String(port), "--strictPort"],
    {
      cwd: APP_DIR,
      env: ENV,
      stdio: ["ignore", "pipe", "pipe"],
    },
  );
  const log = collect(child);
  let spawnError: Error | undefined;
  child.on("error", (error) => (spawnError = error));

  const running = () => child.exitCode === null && child.signalCode === null;
  const stop = async () => {
    if (!running()) return;
    const exited = once(child, "exit");
    child.kill("SIGTERM");
    const timer = setTimeout(() => child.kill("SIGKILL"), 5000);
    try {
      await exited;
    } finally {
      clearTimeout(timer);
    }
  };

  const url = `http://127.0.0.1:${port}`;
  for (let tries = 0; ; tries++) {
    if (spawnError) throw new Error(`preview did not spawn: ${spawnError}`);
    if (!running()) {
      const output = log();
      if (PORT_TAKEN.test(output)) throw new PortTakenError(output);
      throw new Error(`preview exited early:\n${output}`);
    }
    try {
      const response = await fetch(url, { signal: AbortSignal.timeout(2000) });
      await response.body?.cancel();
      return { url, log, stop };
    } catch {
      if (tries > 300) {
        await stop();
        throw new Error(`preview did not start:\n${log()}`);
      }
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
  }
}

/** Fetches a page or asset without following redirects. */
export function get(url: string, path: string) {
  return fetch(`${url}${path}`, { redirect: "manual" });
}
