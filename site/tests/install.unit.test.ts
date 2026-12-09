import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import {
  chmodSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { promisify } from "node:util";

import { afterEach, beforeEach, describe, expect, it } from "vite-plus/test";

/**
 * public/install.sh, run as `curl | sh` runs it, against a fake release: a
 * curl first on PATH serves an archive and checksums.txt from a folder, so
 * nothing reaches GitHub. Each case checks what ends up installed and that
 * no temporary file is left behind.
 */

const run = promisify(execFile);
const SCRIPT = resolve(import.meta.dirname, "../public/install.sh");
const TAG = "v9.9.9";

// The platform the script will detect, so the fake release has its archive.
const os = process.platform === "darwin" ? "darwin" : "linux";
const arch = process.arch === "arm64" ? "arm64" : "amd64";
const ARCHIVE = `imagine_${TAG.slice(1)}_${os}_${arch}.tar.gz`;

let root: string;
let release: string;
let bin: string;
let temp: string;

beforeEach(async () => {
  root = mkdtempSync(join(tmpdir(), "imagine-install-"));
  release = join(root, "release");
  bin = join(root, "bin");
  temp = join(root, "tmp");
  for (const dir of [release, bin, temp, join(root, "fakebin")]) mkdirSync(dir);

  // The release: an archive holding an `imagine` that prints its version.
  const build = join(root, "build");
  mkdirSync(build);
  writeFileSync(join(build, "imagine"), `#!/bin/sh\necho "imagine ${TAG}"\n`, {
    mode: 0o755,
  });
  await run("tar", ["-czf", join(release, ARCHIVE), "-C", build, "imagine"]);
  writeChecksums(sha256(join(release, ARCHIVE)));

  // curl -fsSL -o FILE URL: copy the release file named like the URL's
  // last part, or fail as curl -f does on a 404.
  writeFileSync(
    join(root, "fakebin", "curl"),
    `#!/bin/sh
out="" url=""
while [ $# -gt 0 ]; do
	case "$1" in
	-o) out="$2"; shift 2 ;;
	-*) shift ;;
	*) url="$1"; shift ;;
	esac
done
src="${release}/\${url##*/}"
[ -f "$src" ] || exit 22
cp "$src" "$out"
`,
  );
  chmodSync(join(root, "fakebin", "curl"), 0o755);
});

afterEach(() => rmSync(root, { recursive: true, force: true }));

function sha256(path: string) {
  return createHash("sha256").update(readFileSync(path)).digest("hex");
}

function writeChecksums(hash: string, name = ARCHIVE) {
  writeFileSync(join(release, "checksums.txt"), `${hash}  ${name}\n`);
}

async function install(version = TAG) {
  try {
    const { stdout } = await run("sh", [SCRIPT], {
      env: {
        ...process.env,
        PATH: `${join(root, "fakebin")}:${process.env.PATH}`,
        TMPDIR: temp,
        IMAGINE_VERSION: version,
        IMAGINE_INSTALL_DIR: bin,
      },
    });
    return { code: 0, out: stdout };
  } catch (error) {
    const failed = error as { code: number; stdout: string; stderr: string };
    return { code: failed.code, out: failed.stdout + failed.stderr };
  }
}

// What the install left: the binary's text, and stray temporary files.
function leftovers() {
  return [
    ...readdirSync(temp),
    ...readdirSync(bin).filter((name) => name !== "imagine"),
  ];
}

function installed() {
  const path = join(bin, "imagine");
  return existsSync(path) ? readFileSync(path, "utf8") : null;
}

describe("install.sh", () => {
  it("installs a release whose checksum matches", async () => {
    const result = await install();
    expect(result.code).toBe(0);
    expect(result.out).toContain(`Installed imagine ${TAG}`);
    expect(installed()).toContain(TAG);
    expect(leftovers()).toEqual([]);
  });

  it("replaces an installed imagine", async () => {
    writeFileSync(join(bin, "imagine"), "old\n", { mode: 0o755 });
    expect((await install()).code).toBe(0);
    expect(installed()).toContain(TAG);
    expect(leftovers()).toEqual([]);
  });

  it("refuses an archive whose checksum does not match", async () => {
    writeFileSync(join(bin, "imagine"), "old\n", { mode: 0o755 });
    writeChecksums("0".repeat(64));
    const result = await install();
    expect(result.code).not.toBe(0);
    expect(result.out).toContain("checksum mismatch");
    expect(installed()).toBe("old\n");
    expect(leftovers()).toEqual([]);
  });

  it("refuses an archive checksums.txt does not list", async () => {
    writeFileSync(join(bin, "imagine"), "old\n", { mode: 0o755 });
    writeChecksums("0".repeat(64), "imagine_other.tar.gz");
    const result = await install();
    expect(result.code).not.toBe(0);
    expect(result.out).toContain("does not list");
    expect(installed()).toBe("old\n");
    expect(leftovers()).toEqual([]);
  });

  it("keeps the installed imagine when a download fails", async () => {
    writeFileSync(join(bin, "imagine"), "old\n", { mode: 0o755 });
    rmSync(join(release, "checksums.txt"));
    const result = await install();
    expect(result.code).not.toBe(0);
    expect(result.out).toContain("no checksums.txt");
    expect(installed()).toBe("old\n");
    expect(leftovers()).toEqual([]);
  });

  it("refuses a version that is not a tag", async () => {
    const result = await install("../x");
    expect(result.code).not.toBe(0);
    expect(result.out).toContain("invalid version");
    expect(installed()).toBeNull();
  });
});
