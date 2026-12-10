import { useId } from "react";

import { cn } from "@/lib/utils";

/**
 * A flat white chip naming the Gemini model a feature needs: the Gemini
 * sparkle, "Gemini", a hairline, then the model.
 */
export function GeminiBadge({
  model,
  className,
}: {
  model: string;
  className?: string;
}) {
  // useId's characters are not all safe inside url(#…).
  const gradient = `gemini-${useId().replace(/[^\w-]/g, "")}`;
  return (
    <p
      className={cn(
        "flex w-fit items-center gap-3 rounded-full bg-white py-2.5 pr-5 pl-3.5 text-ink",
        className,
      )}
    >
      <svg aria-hidden width="24" height="24" viewBox="0 0 24 24">
        <defs>
          <linearGradient
            id={gradient}
            x1="0"
            y1="24"
            x2="24"
            y2="0"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0" stopColor="#4796e3" />
            <stop offset="0.5" stopColor="#9168c0" />
            <stop offset="1" stopColor="#d96570" />
          </linearGradient>
        </defs>
        <path
          d="M12 24C12 17.4 6.6 12 0 12C6.6 12 12 6.6 12 0C12 6.6 17.4 12 24 12C17.4 12 12 17.4 12 24Z"
          fill={`url(#${gradient})`}
        />
      </svg>
      <span className="font-heading text-[18px] leading-6 font-bold tracking-[-0.01em]">
        Gemini
      </span>
      <span aria-hidden className="h-[18px] w-px bg-[#dddddd]" />
      <span className="font-mono text-[16px] leading-[22px] font-semibold text-[#555555]">
        {model}
      </span>
    </p>
  );
}
