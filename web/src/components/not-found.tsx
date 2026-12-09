import { Link } from "@tanstack/react-router";

import { Button } from "@/components/brand/button";
import { Mark } from "@/components/brand/mark";

export function NotFound() {
  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-5 bg-background p-6 text-center">
      <Mark className="text-signal size-12" />
      <h1 className="font-heading text-[40px] leading-[42px] font-extrabold tracking-[-0.04em]">
        Page not found.
      </h1>
      <p className="text-soft">The page you're looking for doesn't exist.</p>
      <Button nativeButton={false} render={<Link to="/" />}>
        Back home
      </Button>
    </div>
  );
}
