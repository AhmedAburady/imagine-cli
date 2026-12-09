import { Link } from "@tanstack/react-router";

import { Wordmark } from "@/components/brand/mark";
import { buttonVariants } from "@/components/ui/button";
import { githubUrl } from "@/lib/shared";
import { cn } from "@/lib/utils";

const ghost = cn(
  buttonVariants({ variant: "ghost", size: "lg" }),
  "font-heading font-semibold text-white max-sm:h-11",
);

/** The top of the page: the wordmark, the docs, the repo and the installer. */
export function Nav() {
  return (
    <header className="absolute inset-x-0 top-0 z-30">
      <nav className="mx-auto flex h-20 max-w-[1360px] items-center justify-between gap-3 px-5 sm:px-8 lg:px-10">
        <Link
          to="/"
          aria-label="imagine"
          className="rounded-md text-white outline-none focus-visible:ring-3 focus-visible:ring-ring/30"
        >
          <Wordmark markClassName="text-lime" />
        </Link>
        <div className="flex items-center gap-1">
          <Link to="/docs/$" params={{ _splat: "" }} className={ghost}>
            Docs
          </Link>
          {/* On a phone the row has room for two; GitHub is also in the
              close and the footer. */}
          <a href={githubUrl} className={cn(ghost, "max-sm:hidden")}>
            GitHub
          </a>
          <Link
            to="/docs/$"
            params={{ _splat: "installation" }}
            className={cn(
              buttonVariants({ size: "lg" }),
              "ml-1 font-heading font-bold max-sm:h-11",
            )}
          >
            Install
          </Link>
        </div>
      </nav>
    </header>
  );
}
