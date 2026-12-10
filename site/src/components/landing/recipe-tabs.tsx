import { type KeyboardEvent, useRef } from "react";

import { cn } from "@/lib/utils";

/**
 * Tabs on an ink pill, one selected, as the WAI-ARIA tabs pattern has them:
 * a click selects one, and with focus on the selected tab the arrow keys,
 * Home and End move the selection. The plain tab (the first) lights white,
 * the rest lime. `tabId` and `panelId` tie each tab to the panel it shows.
 */
export function RecipeTabs<Name extends string>({
  names,
  value,
  onChange,
  label,
  tabId,
  panelId,
  className,
}: {
  names: readonly Name[];
  value: Name;
  onChange: (name: Name) => void;
  label: string;
  tabId: (name: Name) => string;
  panelId: string;
  className?: string;
}) {
  const tabs = useRef(new Map<Name, HTMLButtonElement>());

  const select = (index: number) => {
    const name = names[(index + names.length) % names.length];
    onChange(name);
    tabs.current.get(name)?.focus();
  };

  const onKeyDown = (event: KeyboardEvent) => {
    const at = names.indexOf(value);
    const to = {
      ArrowRight: at + 1,
      ArrowLeft: at - 1,
      Home: 0,
      End: names.length - 1,
    }[event.key];
    if (to === undefined) return;
    event.preventDefault();
    select(to);
  };

  return (
    <div
      role="tablist"
      aria-label={label}
      className={cn(
        "flex w-fit max-w-full items-center gap-1 rounded-full bg-ink p-1.5",
        className,
      )}
    >
      {names.map((name, index) => {
        const selected = name === value;
        return (
          <button
            key={name}
            id={tabId(name)}
            ref={(tab) => {
              if (tab) tabs.current.set(name, tab);
              else tabs.current.delete(name);
            }}
            type="button"
            role="tab"
            aria-selected={selected}
            aria-controls={panelId}
            tabIndex={selected ? 0 : -1}
            onClick={() => onChange(name)}
            onKeyDown={onKeyDown}
            className={cn(
              "cursor-pointer rounded-full px-2 py-2 font-mono text-[13px] leading-6 font-bold outline-none focus-visible:ring-2 focus-visible:ring-lime min-[380px]:px-3.5 min-[380px]:text-[14px] sm:px-5 sm:py-2.5 sm:text-[18px]",
              !selected && "text-white/70 hover:text-white",
              selected &&
                (index === 0 ? "bg-white text-ink" : "bg-lime text-ink"),
            )}
          >
            {name}
          </button>
        );
      })}
    </div>
  );
}
