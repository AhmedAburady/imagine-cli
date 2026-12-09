import { githubUrl, site } from "./shared";

/**
 * The social cards a page can share with: 1200 x 630 covers in public/og,
 * designed in the "imagine-cli" Paper file (Web assets page). Pages without
 * their own share the default.
 */
export type OgImage = "default" | "docs";

/** The canonical address of a path: the one origin, no trailing slash. */
export function canonicalUrl(path: string) {
  const clean = path.length > 1 ? path.replace(/\/+$/, "") : path;
  return clean === "/" ? `${site.url}/` : `${site.url}${clean}`;
}

/** Title, description, social cards and canonical address for a page. */
export function seo({
  title,
  description,
  path,
  image = "default",
}: {
  title: string;
  description: string;
  path: string;
  image?: OgImage;
}) {
  const url = canonicalUrl(path);
  const imageUrl = `${site.url}/og/${image}.jpg`;
  return {
    meta: [
      { title },
      { name: "description", content: description },
      { property: "og:title", content: title },
      { property: "og:description", content: description },
      { property: "og:url", content: url },
      { property: "og:site_name", content: site.name },
      { property: "og:type", content: "website" },
      { property: "og:image", content: imageUrl },
      { property: "og:image:type", content: "image/jpeg" },
      { property: "og:image:width", content: "1200" },
      { property: "og:image:height", content: "630" },
      { property: "og:image:alt", content: title },
      { name: "twitter:card", content: "summary_large_image" },
      { name: "twitter:image", content: imageUrl },
    ],
    links: [{ rel: "canonical", href: url }],
  };
}

/** The sitemap: the landing page and every docs page. */
export function sitemapXml(docsUrls: string[]) {
  const urls = ["/", ...docsUrls]
    .map((path) => `  <url><loc>${canonicalUrl(path)}</loc></url>`)
    .join("\n");
  return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls}
</urlset>
`;
}

/**
 * Structured data for the landing page: imagine as a free command-line
 * application, and the site itself.
 */
export function homeStructuredData() {
  const version = import.meta.env.VITE_IMAGINE_VERSION;
  return {
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "SoftwareApplication",
        "@id": `${site.url}/#app`,
        name: site.name,
        description: site.description,
        url: `${site.url}/`,
        image: `${site.url}/og/default.jpg`,
        applicationCategory: "DeveloperApplication",
        applicationSubCategory: "Command-line tool",
        operatingSystem: "macOS, Linux, Windows",
        downloadUrl: `${site.url}/install.sh`,
        installUrl: `${site.url}/docs/installation`,
        ...(version ? { softwareVersion: version.replace(/^v/, "") } : {}),
        license: "https://www.gnu.org/licenses/agpl-3.0.html",
        isAccessibleForFree: true,
        offers: { "@type": "Offer", price: "0", priceCurrency: "USD" },
        sameAs: [githubUrl],
      },
      {
        "@type": "WebSite",
        "@id": `${site.url}/#website`,
        url: `${site.url}/`,
        name: site.name,
        description: site.description,
        inLanguage: "en",
        about: { "@id": `${site.url}/#app` },
      },
    ],
  };
}

/** Structured data for a docs page: a technical article about imagine. */
export function docsStructuredData(page: {
  title: string;
  description: string;
  path: string;
}) {
  return {
    "@context": "https://schema.org",
    "@type": "TechArticle",
    headline: page.title,
    description: page.description,
    url: canonicalUrl(page.path),
    inLanguage: "en",
    image: `${site.url}/og/docs.jpg`,
    about: { "@id": `${site.url}/#app` },
    isPartOf: { "@id": `${site.url}/#website` },
  };
}

/** What a page no route matched adds: keep it out of search results. */
export const notFoundMeta = [{ name: "robots", content: "noindex, nofollow" }];
