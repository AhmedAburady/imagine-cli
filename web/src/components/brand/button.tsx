import { cva, type VariantProps } from "class-variance-authority";

import { Button as UIButton } from "@/components/ui/button";
import { cn } from "@/lib/utils";

// Brand colours over the preset's Button. Shape and size stay the preset's
// (pass size through as usual); only fill, text and type change, and cn
// resolves each conflict in the brand's favour, so the vendored component
// stays as shadcn ships it.
const brandButton = cva("font-heading font-semibold", {
  variants: {
    variant: {
      primary: "bg-lime text-ink hover:bg-lime/85",
      secondary: "bg-violet text-white hover:bg-violet/85",
      neutral: "bg-contrast text-contrast-foreground hover:bg-contrast/85",
      subtle: "bg-muted text-foreground hover:bg-muted/70",
      danger: "bg-pink text-ink hover:bg-pink/85",
      ghost: "bg-transparent text-foreground hover:bg-muted",
    },
  },
  defaultVariants: { variant: "primary" },
});

export type ButtonProps = Omit<
  React.ComponentProps<typeof UIButton>,
  "variant"
> &
  VariantProps<typeof brandButton>;

export function Button({ variant, className, ...props }: ButtonProps) {
  return (
    <UIButton className={cn(brandButton({ variant }), className)} {...props} />
  );
}
