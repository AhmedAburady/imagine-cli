import type { Ref } from "react";

import { cn } from "@/lib/utils";

import { Shader, type ShaderHandle } from "./shader";
import { DOT_REVEAL } from "./shaders";

/**
 * An image a scene reveals out of dots: the shader draws over the plain
 * image, from a field of dots at u_reveal 0 to the image itself at 1. The
 * plain image is what shows without JavaScript or WebGL.
 */
export function Reveal({
  src,
  alt,
  handle,
  className,
}: {
  src: string;
  alt: string;
  handle: Ref<ShaderHandle>;
  className?: string;
}) {
  return (
    <div className={cn("relative overflow-hidden bg-ink", className)}>
      <img
        src={src}
        alt={alt}
        draggable={false}
        className="absolute inset-0 size-full object-cover"
      />
      <Shader
        ref={handle}
        fragment={DOT_REVEAL}
        image={src}
        initial={{ u_reveal: 0 }}
        className="absolute inset-0"
      />
    </div>
  );
}
