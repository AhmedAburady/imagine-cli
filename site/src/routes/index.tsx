import { createFileRoute } from "@tanstack/react-router";

import { Agent } from "@/components/landing/agent";
import { Batch } from "@/components/landing/batch";
import { Edit } from "@/components/landing/edit";
import { Finale } from "@/components/landing/finale";
import { Footer } from "@/components/landing/footer";
import { Hero } from "@/components/landing/hero";
import { Providers } from "@/components/landing/providers";
import { Recipes } from "@/components/landing/recipes";
import { homeStructuredData, seo } from "@/lib/seo";
import { site } from "@/lib/shared";

export const Route = createFileRoute("/")({
  head: () => ({
    ...seo({ title: site.title, description: site.description, path: "/" }),
    scripts: [
      {
        type: "application/ld+json",
        children: JSON.stringify(homeStructuredData()),
      },
    ],
  }),
  component: Home,
});

function Home() {
  return (
    <main className="flex flex-col">
      <Hero />
      <Edit />
      <Recipes />
      <Batch />
      <Providers />
      <Agent />
      <Finale />
      <Footer />
    </main>
  );
}
