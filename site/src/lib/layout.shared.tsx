import type { BaseLayoutProps } from "fumadocs-ui/layouts/shared";

import { githubUrl, site } from "./shared";

export function baseOptions(): BaseLayoutProps {
  return {
    nav: { title: site.name, url: "/" },
    githubUrl,
  };
}
