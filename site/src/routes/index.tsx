import { createFileRoute } from "@tanstack/react-router";

import { Agent } from "@/components/landing/agent";
import { Batch } from "@/components/landing/batch";
import { Edit } from "@/components/landing/edit";
import { Finale } from "@/components/landing/finale";
import { Footer } from "@/components/landing/footer";
import { Hero } from "@/components/landing/hero";
import { Providers } from "@/components/landing/providers";

export const Route = createFileRoute("/")({ component: Home });

function Home() {
  return (
    <main className="flex flex-col">
      <Hero />
      <Edit />
      <Batch />
      <Providers />
      <Agent />
      <Finale />
      <Footer />
    </main>
  );
}
