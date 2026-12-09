import { cn } from "@/lib/utils";

// ToolPill is the brand's floating toolbar: a raised pill that sits over the
// stage, holding tool toggles, actions and the brush size.
export function ToolPill({
  className,
  children,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      className={cn(
        "bg-raised text-raised-foreground ring-raised-line flex items-center gap-1.5 rounded-[16px] p-1.5 shadow-lg ring-1",
        className,
      )}
      {...props}
    >
      {children}
    </div>
  );
}

export function ToolDivider() {
  return (
    <span aria-hidden className="mx-0.5 h-[22px] w-px shrink-0 bg-[#dddddd]" />
  );
}

// ToolClasses style a plain button or toggle as a pill item; pass them to
// the vendored Toggle, ToggleGroupItem or TabsTrigger through className.
// Pass toolItem (and toolItemActive) to the vendored Toggle,
// ToggleGroupItem or TabsTrigger through className. The dark: variants
// matter: the vendored parts carry their own dark: styles, which outrank
// plain classes, and cn drops them only for a same-variant brand class.
export const toolItem =
  "h-9 rounded-[11px] border-0 px-3.5 font-heading text-sm font-semibold text-raised-foreground shadow-none hover:bg-[#f0f0f0] hover:text-raised-foreground disabled:opacity-35 dark:text-raised-foreground dark:hover:bg-[#f0f0f0] dark:hover:text-raised-foreground";
export const toolItemActive =
  "aria-pressed:bg-violet aria-pressed:font-bold aria-pressed:text-white data-pressed:bg-violet data-pressed:font-bold data-pressed:text-white data-active:bg-violet data-active:font-bold data-active:text-white dark:data-active:border-transparent dark:data-active:bg-violet dark:data-active:text-white dark:data-pressed:bg-violet dark:data-pressed:text-white";
