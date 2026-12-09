import { CircleAlert } from "lucide-react";

import {
  Item,
  ItemContent,
  ItemDescription,
  ItemMedia,
} from "@/components/ui/item";

// Pieces both sidebars (painting and result) use.

// ActionError is a request from the sidebar (Cancel, Done, a new round)
// that failed.
export function ActionError({ message }: { message: string }) {
  return (
    <Item
      variant="outline"
      size="xs"
      className="rounded-lg border-destructive/40"
    >
      <ItemMedia variant="icon" className="text-destructive">
        <CircleAlert />
      </ItemMedia>
      <ItemContent>
        <ItemDescription className="line-clamp-3">{message}</ItemDescription>
      </ItemContent>
    </Item>
  );
}

// RegionSwatch is a region's colour, as on the image.
export function RegionSwatch({ color }: { color: string }) {
  return (
    <span
      aria-hidden
      className="size-3 shrink-0 rounded-sm"
      style={{ background: color }}
    />
  );
}
