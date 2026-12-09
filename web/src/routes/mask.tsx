import { createFileRoute } from "@tanstack/react-router";

import { MaskEditor } from "@/features/mask/mask-editor";

// Opened by `imagine -i image.png --mask`.
export const Route = createFileRoute("/mask")({
  head: () => ({ meta: [{ title: "Mask editor · imagine" }] }),
  component: MaskEditor,
});
