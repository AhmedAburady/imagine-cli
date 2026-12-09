import { createFileRoute, notFound } from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import {
  DocsBody,
  DocsDescription,
  DocsPage,
  DocsTitle,
  MarkdownCopyButton,
  ViewOptionsPopover,
} from "fumadocs-ui/layouts/docs/page";
import { Suspense, use } from "react";

import { useMDXComponents } from "@/components/mdx";
import { docsStructuredData, seo } from "@/lib/seo";
import { gitConfig, githubUrl, site } from "@/lib/shared";
import { docs, source } from "@/lib/source";

export const Route = createFileRoute("/docs/$")({
  component: Page,
  loader: async ({ params }) => {
    const slugs = params._splat?.split("/").filter(Boolean) ?? [];
    const data = await serverLoader({ data: slugs });
    await docs.getPage(data.path)?.preload();
    return data;
  },
  head: ({ loaderData, match }) =>
    loaderData
      ? {
          ...seo({
            title: `${loaderData.title} · ${site.name}`,
            description: loaderData.description,
            path: match.pathname,
            image: "docs",
          }),
          scripts: [
            {
              type: "application/ld+json",
              children: JSON.stringify(
                docsStructuredData({
                  title: loaderData.title,
                  description: loaderData.description,
                  path: match.pathname,
                }),
              ),
            },
          ],
        }
      : {},
});

const serverLoader = createServerFn({ method: "GET" })
  .validator((slugs: unknown) => {
    if (
      !Array.isArray(slugs) ||
      !slugs.every((slug) => typeof slug === "string")
    )
      throw new TypeError("slugs must be an array of strings");
    return slugs as string[];
  })
  .handler(async ({ data: slugs }) => {
    const page = source.getPage(slugs);
    if (!page) throw notFound();

    return {
      path: page.path,
      title: page.data.title,
      description: page.data.description ?? site.description,
      markdownUrl: `${page.url}.md`,
    };
  });

function Content({ path, markdownUrl }: { path: string; markdownUrl: string }) {
  const page = docs.getPage(path);
  if (!page) throw new Error(`unknown page: ${path}`);

  const { toc } = use(page.load());
  const MDX = page.body;

  return (
    <DocsPage toc={toc}>
      <DocsTitle className="font-heading">{page.title}</DocsTitle>
      <DocsDescription>{page.description}</DocsDescription>
      <div className="-mt-4 flex flex-row items-center gap-2 border-b pb-6">
        <MarkdownCopyButton markdownUrl={markdownUrl} />
        <ViewOptionsPopover
          markdownUrl={markdownUrl}
          githubUrl={`${githubUrl}/blob/${gitConfig.branch}/${gitConfig.contentDir}/${encodeURI(path)}`}
        />
      </div>
      <DocsBody className="prose-headings:font-heading [&_td_code]:whitespace-nowrap">
        <MDX components={useMDXComponents()} />
      </DocsBody>
    </DocsPage>
  );
}

function Page() {
  const { path, markdownUrl } = Route.useLoaderData();

  return (
    <Suspense>
      <Content path={path} markdownUrl={markdownUrl} />
    </Suspense>
  );
}
