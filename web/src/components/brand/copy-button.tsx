import { Check, Copy } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { Button, type ButtonProps } from "@/components/brand/button";

// CopyButton copies text to the clipboard and says so for a moment. A
// refused write (no permission, an insecure page) leaves it as it was.
export function CopyButton({
  text,
  label = "Copy",
  icon = true,
  ...props
}: Omit<ButtonProps, "onClick" | "children"> & {
  text: string;
  label?: string;
  icon?: boolean;
}) {
  const [copied, setCopied] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);
  return (
    <Button
      {...props}
      onClick={() =>
        void navigator.clipboard.writeText(text).then(
          () => {
            setCopied(true);
            clearTimeout(timer.current);
            timer.current = setTimeout(() => setCopied(false), 1500);
          },
          () => {},
        )
      }
    >
      {copied ? <Check /> : icon && <Copy />}
      {copied ? "Copied" : label}
    </Button>
  );
}
