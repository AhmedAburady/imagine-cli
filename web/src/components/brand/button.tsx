import { cva, type VariantProps } from "class-variance-authority";

import { Button as UIButton } from "@/components/ui/button";
import { cn } from "@/lib/utils";

// Brand variants over the preset's Button: cn resolves each conflict in the
// brand's favour, so the vendored component stays as shadcn ships it.
const brandButton = cva(
  "rounded-md border-0 font-heading font-bold transition-[background-color,opacity] disabled:opacity-35",
  {
    variants: {
      variant: {
        primary: "bg-lime text-ink font-extrabold hover:bg-[#e7ff5c]",
        secondary: "bg-violet font-extrabold text-white hover:bg-[#9a47ff]",
        neutral: "bg-contrast text-contrast-foreground hover:bg-contrast/85",
        danger: "bg-pink text-ink hover:bg-[#ff95e1]",
        outline:
          "border-signal text-signal hover:bg-signal/10 border-2 border-solid bg-transparent",
        ghost: "bg-transparent text-foreground hover:bg-muted",
      },
      size: {
        lg: "h-12 px-[22px] text-base",
        md: "h-[46px] px-[14px] text-[15px]",
        sm: "h-8 rounded-full px-3 text-[13px]",
        xs: "h-6 rounded-full px-2.5 text-xs",
        icon: "size-8 rounded-sm",
      },
    },
    defaultVariants: { variant: "primary", size: "lg" },
  },
);

export type ButtonProps = Omit<
  React.ComponentProps<typeof UIButton>,
  "variant" | "size"
> &
  VariantProps<typeof brandButton>;

export function Button({ variant, size, className, ...props }: ButtonProps) {
  return (
    <UIButton
      className={cn(brandButton({ variant, size }), className)}
      {...props}
    />
  );
}
