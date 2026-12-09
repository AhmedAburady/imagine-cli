import { Link } from "@tanstack/react-router";
import { Book, FileText, Tag } from "lucide-react";

import { githubUrl } from "@/lib/shared";

const link =
  "flex items-center gap-2 rounded-md outline-none hover:text-lime focus-visible:ring-3 focus-visible:ring-lime/40";

/** The foot of the page: the license, and the docs, repo, releases and llms.txt. */
export function Footer() {
  return (
    <footer className="bg-ink text-white">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-5 px-5 py-8 font-heading text-[15px] leading-5 font-semibold sm:flex-row sm:items-center sm:justify-between sm:px-8 lg:px-10">
        <p className="text-[#bdbdbd]">imagine is open source under AGPL-3.0.</p>
        <nav className="flex flex-wrap gap-x-7 gap-y-3">
          <Link to="/docs/$" params={{ _splat: "" }} className={link}>
            <Book aria-hidden className="size-[18px]" />
            Docs
          </Link>
          <a href={githubUrl} className={link}>
            <GitHub />
            GitHub
          </a>
          <a href={`${githubUrl}/releases`} className={link}>
            <Tag aria-hidden className="size-[18px]" />
            Releases
          </a>
          <a href="/llms.txt" className={link}>
            <FileText aria-hidden className="size-[18px]" />
            llms.txt
          </a>
        </nav>
      </div>
    </footer>
  );
}

// GitHub's mark (lucide no longer ships brand icons).
function GitHub() {
  return (
    <svg aria-hidden viewBox="0 0 24 24" className="size-[18px] fill-current">
      <path d="M12 2C6.48 2 2 6.58 2 12.23c0 4.52 2.87 8.35 6.84 9.7.5.1.68-.22.68-.49v-1.7c-2.78.62-3.37-1.21-3.37-1.21-.46-1.18-1.11-1.5-1.11-1.5-.91-.64.07-.62.07-.62 1 .07 1.53 1.06 1.53 1.06.9 1.56 2.34 1.11 2.91.85.09-.66.35-1.11.63-1.37-2.22-.26-4.56-1.14-4.56-5.07 0-1.12.39-2.04 1.03-2.76-.1-.26-.45-1.3.1-2.71 0 0 .84-.28 2.75 1.05A9.4 9.4 0 0 1 12 6.84c.85 0 1.7.12 2.5.34 1.91-1.33 2.75-1.05 2.75-1.05.55 1.41.2 2.45.1 2.71.64.72 1.03 1.64 1.03 2.76 0 3.94-2.34 4.8-4.57 5.06.36.32.68.94.68 1.9v2.81c0 .27.18.6.69.49A10.1 10.1 0 0 0 22 12.23C22 6.58 17.52 2 12 2Z" />
    </svg>
  );
}
