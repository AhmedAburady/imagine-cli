import { cloudflare } from "@cloudflare/vite-plugin";
import tailwindcss from "@tailwindcss/vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import viteReact from "@vitejs/plugin-react";
import { fumadocsMdx } from "fumadocs-mdx/vite";
import { defineConfig, lazyPlugins } from "vite-plus";

// Generated, vendored or not ours to touch: left out of lint and format.
const ignorePatterns = [
  ".agents/**",
  ".claude/**",
  "dist/**",
  ".cloudflare/**",
  ".tanstack/**",
  ".source/**",
  "content/**",
  "src/routeTree.gen.ts",
  "src/components/ui/**",
  // beUI's before-after slider and the helpers it brings, installed with
  // `shadcn add @beui/before-after-slider` and kept as the registry ships them.
  "src/components/motion/**",
  "src/lib/ease.ts",
  "src/lib/hooks/use-hover-capable.ts",
  "src/lib/i18n.tsx",
  "src/lib/touch.ts",
  "**/*.md",
];

const config = defineConfig({
  // Bundling them puts Start's runtime in shared chunks that import each
  // other; source execution order keeps a module from running before its
  // imports have.
  environments: {
    ssr: {
      build: { rolldownOptions: { output: { strictExecutionOrder: true } } },
      // The Fumadocs MDX macro turns `defineDocs` into imports of the first
      // two, and the first imports the third, so Vite's scan of the source
      // never sees them: without this it finds them on the first request
      // and re-bundles mid-render (vite.dev, "Dependency Pre-Bundling",
      // Customizing the Behavior). Top-level `optimizeDeps` only reaches the
      // client environment (vite.dev, Environment API), so it goes here.
      optimizeDeps: {
        include: [
          "fumadocs-mdx/runtime/macro",
          "fumadocs-core/source/schema",
          "fumadocs-core/server",
        ],
      },
    },
  },
  // TanStack Devtools already pipes the browser's console to the terminal
  // and the server's back to the browser. Vite's own forwarding, on by
  // default when a coding agent starts the server, would feed those two
  // into each other: one browser error echoes between them without end.
  server: { port: 3000, forwardConsole: false },
  resolve: { tsconfigPaths: true },
  // The React Compiler runs natively through oxc-transform-react, not Babel.
  // Cloudflare runs the server build as a Worker (cloudflare.config.ts), in
  // workerd in dev too; TanStack Start's server lives in the ssr environment.
  // Vitest leaves it out: the HTTP tests build and preview the real Worker.
  plugins: lazyPlugins(() => [
    ...(process.env.VITEST
      ? []
      : [cloudflare({ viteEnvironment: { name: "ssr" } })]),
    // Compiles content/docs MDX for `defineDocs` in src/lib/source.ts.
    fumadocsMdx(),
    tailwindcss(),
    tanstackStart(),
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
      stylesheet: "./src/app.css",
      functions: ["cn", "cva"],
    },
  },
  test: {
    projects: [
      {
        // Server modules in Node; the app's plugins are not needed, only
        // its `@/` paths.
        extends: false,
        resolve: { tsconfigPaths: true },
        test: {
          name: "unit",
          // Plus scripts the site serves, run as they would be (install.sh).
          include: ["src/**/*.test.ts", "tests/**/*.unit.test.ts"],
          environment: "node",
        },
      },
      {
        // The production build, started per test file and called over HTTP.
        extends: false,
        test: {
          name: "http",
          include: ["tests/**/*.http.test.ts"],
          environment: "node",
          testTimeout: 20_000,
          hookTimeout: 120_000,
          fileParallelism: false,
        },
      },
    ],
  },
});

export default config;
