import { fileURLToPath } from "node:url";

import tailwindcss from "@tailwindcss/vite";
import { devtools } from "@tanstack/devtools-vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import viteReact from "@vitejs/plugin-react";
import { defineConfig, lazyPlugins } from "vite-plus";

// Generated, vendored or not ours to touch: left out of lint and format.
const ignorePatterns = [
  ".agents/**",
  ".claude/**",
  "dist/**",
  ".tanstack/**",
  "src/routeTree.gen.ts",
  "src/components/ui/**",
  "src/hooks/use-mobile.ts",
  "**/*.md",
];

// imagine's browser UI (the --mask editor, and what comes next) is a Start
// app built in SPA mode: the build prerenders the root shell to a static
// _shell.html, and the client output lands in internal/webui, which the Go
// binary embeds and serves from a local server. Nothing runs on a JS
// server, so the app has no server functions or server routes; it talks to
// the Go server's /api.
const config = defineConfig({
  environments: {
    client: { build: { outDir: "../internal/webui/dist", emptyOutDir: true } },
  },
  // TanStack Devtools already pipes the browser's console to the terminal
  // and the server's back to the browser. Vite's own forwarding, on by
  // default when a coding agent starts the server, would feed those two
  // into each other: one browser error echoes between them without end.
  // In dev, /api goes to an imagine session started with
  // IMAGINE_WEB_PORT=5174 (see AGENTS.md).
  server: {
    forwardConsole: false,
    proxy: { "/api": "http://127.0.0.1:5174" },
  },
  resolve: {
    tsconfigPaths: true,
    // The preset's styles.css imports its Figtree font, which brand.css
    // replaces. Pointing the import at an empty sheet keeps 30 kB of unused
    // font out of the binary while styles.css stays exactly as the preset
    // writes it.
    alias: [
      {
        find: /^@fontsource-variable\/figtree$/,
        replacement: fileURLToPath(
          new URL("./src/stubs/empty.css", import.meta.url),
        ),
      },
    ],
  },
  // The React Compiler runs natively through oxc-transform-react, not Babel.
  plugins: lazyPlugins(() => [
    devtools(),
    tailwindcss(),
    tanstackStart({ spa: { enabled: true } }),
    viteReact({ compiler: true }),
  ]),
  // `vp check` formats, lints and, with typeCheck, typechecks in one pass.
  lint: {
    plugins: ["eslint", "typescript", "unicorn", "oxc", "react", "jsx-a11y"],
    categories: {
      correctness: "error",
    },
    env: {
      builtin: true,
      browser: true,
    },
    ignorePatterns,
    options: {
      typeAware: true,
      typeCheck: true,
    },
  },
  fmt: {
    printWidth: 80,
    ignorePatterns,
    sortImports: true,
    sortTailwindcss: {
      // app.css compiles the preset and the brand, so brand classes sort too.
      stylesheet: "./src/app.css",
      functions: ["cn", "cva"],
    },
  },
  test: {
    include: ["src/**/*.test.ts"],
    environment: "node",
  },
});

export default config;
