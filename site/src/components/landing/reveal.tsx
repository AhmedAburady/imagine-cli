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
  ref,
  className,
}: {
  src: string;
  alt: string;
  ref: Ref<ShaderHandle>;
  className?: string;
}) {
  return (
    <div className={cn("relative overflow-hidden bg-ink", className)}>
      {/* Hidden while the scene will develop it (see app.css); the scene
          shows it once the dots have turned into it, in case WebGL is
          missing. */}
      <img
        data-developed
        data-enter
        src={src}
        alt={alt}
        draggable={false}
        loading="lazy"
        className="absolute inset-0 size-full object-cover"
      />
      <Shader
        ref={ref}
        fragment={DOT_REVEAL}
        images={[src]}
        initial={{ u_reveal: 0 }}
        className="absolute inset-0"
      />
    </div>
  );
}
