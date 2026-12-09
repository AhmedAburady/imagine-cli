import type { BaseLayoutProps } from "fumadocs-ui/layouts/shared";
import {
  ThemeSwitch,
  type ThemeSwitchProps,
} from "fumadocs-ui/layouts/shared/slots/theme-switch";

import { Wordmark } from "@/components/brand/mark";

import { githubUrl } from "./shared";

// The release the site was built for, baked in at build time so it is in
// the server-rendered page; "dev" when built without one.
const version = import.meta.env.VITE_IMAGINE_VERSION || "dev";

/**
 * The sidebar's theme switch, with the version in the free space before it:
 * the strip at the foot of the docs sidebar is GitHub, the version, then
 * the switch.
 */
function VersionAndThemeSwitch(props: ThemeSwitchProps) {
  return (
    <>
      <a
        href={
          version === "dev"
            ? `${githubUrl}/releases`
            : `${githubUrl}/releases/tag/${version}`
        }
        className="flex-1 text-center font-mono text-xs font-medium hover:text-fd-foreground"
      >
        {version}
      </a>
      <ThemeSwitch {...props} />
    </>
  );
}

export function baseOptions(): BaseLayoutProps {
  return {
    nav: { title: <Wordmark />, url: "/" },
    githubUrl,
    slots: { themeSwitch: VersionAndThemeSwitch },
  };
}
