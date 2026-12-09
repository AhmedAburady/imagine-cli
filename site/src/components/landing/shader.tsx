import {
  type Ref,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
} from "react";

import { cn } from "@/lib/utils";

/**
 * A WebGL canvas that fills its box and runs one fragment shader, over
 * images or on its own. With several images, the uniforms u_from and u_to
 * pick which two the shader sees, as u_image and u_next. The canvas exists only while its box is near the
 * screen, so the page never holds more GL contexts than it shows. Uniforms
 * live in a plain object the owner animates with GSAP; each frame uploads
 * them. With an image, nothing is drawn until it has loaded, so what is
 * underneath shows until then.
 */

type Uniforms = Record<string, number | number[]>;
export type ShaderHandle = { uniforms: Uniforms };

/** Declarations and helpers every fragment here starts with. */
const COMMON = /* glsl */ `
precision highp float;
uniform vec2 u_res;
uniform float u_time;
uniform float u_dpr;
uniform sampler2D u_image;
uniform sampler2D u_next;
uniform vec2 u_image_res;

float hash(vec2 p) {
  return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453);
}

float noise(vec2 p) {
  vec2 i = floor(p);
  vec2 f = fract(p);
  vec2 u = f * f * (3.0 - 2.0 * f);
  return mix(
    mix(hash(i), hash(i + vec2(1.0, 0.0)), u.x),
    mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), u.x),
    u.y
  );
}

// The image as object-fit: cover would place it, at a point of the canvas
// (0 to 1).
vec3 cover(sampler2D image, vec2 uv) {
  float box = u_res.x / u_res.y;
  float shape = u_image_res.x / u_image_res.y;
  vec2 scale = box > shape ? vec2(1.0, shape / box) : vec2(box / shape, 1.0);
  return texture2D(image, (uv - 0.5) * scale + 0.5).rgb;
}

vec3 picture(vec2 uv) {
  return cover(u_image, uv);
}

vec3 nextPicture(vec2 uv) {
  return cover(u_next, uv);
}
`;

const VERTEX = `
attribute vec2 a_position;
void main() {
  gl_Position = vec4(a_position, 0.0, 1.0);
}
`;

function compile(gl: WebGLRenderingContext, kind: number, source: string) {
  const shader = gl.createShader(kind);
  if (!shader) throw new Error("WebGL: createShader failed");
  gl.shaderSource(shader, source);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    throw new Error(
      gl.getShaderInfoLog(shader) ?? "WebGL: the shader did not compile",
    );
  }
  return shader;
}

function link(gl: WebGLRenderingContext, fragment: string) {
  const program = gl.createProgram();
  gl.attachShader(program, compile(gl, gl.VERTEX_SHADER, VERTEX));
  gl.attachShader(program, compile(gl, gl.FRAGMENT_SHADER, COMMON + fragment));
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    throw new Error(
      gl.getProgramInfoLog(program) ?? "WebGL: the program did not link",
    );
  }
  return program;
}

function upload(
  gl: WebGLRenderingContext,
  location: WebGLUniformLocation,
  value: number | number[],
) {
  if (typeof value === "number") gl.uniform1f(location, value);
  else if (value.length === 2) gl.uniform2fv(location, value);
  else if (value.length === 3) gl.uniform3fv(location, value);
  else if (value.length === 4) gl.uniform4fv(location, value);
}

/** Starts drawing into `canvas`; returns the function that stops it. */
function start(
  canvas: HTMLCanvasElement,
  fragment: string,
  images: string[],
  uniforms: Uniforms,
  continuous: boolean,
) {
  const gl = canvas.getContext("webgl", { antialias: false });
  if (!gl) return undefined;

  // A shader the GPU refuses gives its context back at once, rather than
  // leave it for the browser to collect.
  let program: WebGLProgram;
  try {
    program = link(gl, fragment);
  } catch (error) {
    gl.getExtension("WEBGL_lose_context")?.loseContext();
    throw error;
  }
  gl.useProgram(program);

  gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
  gl.bufferData(
    gl.ARRAY_BUFFER,
    new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]),
    gl.STATIC_DRAW,
  );
  const position = gl.getAttribLocation(program, "a_position");
  gl.enableVertexAttribArray(position);
  gl.vertexAttribPointer(position, 2, gl.FLOAT, false, 0, 0);

  const locations = new Map<string, WebGLUniformLocation | null>();
  const locate = (name: string) => {
    if (!locations.has(name))
      locations.set(name, gl.getUniformLocation(program, name));
    return locations.get(name) ?? null;
  };

  // Every image becomes a texture; nothing is drawn until all have loaded.
  let imageSize = [1, 1];
  let loading = images.length;
  const pictures = images.map((source) => {
    const texture = gl.createTexture();
    const picture = new Image();
    picture.decoding = "async";
    picture.onload = () => {
      gl.bindTexture(gl.TEXTURE_2D, texture);
      gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true);
      gl.texImage2D(
        gl.TEXTURE_2D,
        0,
        gl.RGBA,
        gl.RGBA,
        gl.UNSIGNED_BYTE,
        picture,
      );
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
      imageSize = [picture.naturalWidth, picture.naturalHeight];
      loading -= 1;
    };
    picture.src = source;
    return { texture, picture };
  });
  gl.uniform1i(locate("u_image"), 0);
  gl.uniform1i(locate("u_next"), 1);
  const bind = (unit: number, index: unknown) => {
    const texture = pictures[typeof index === "number" ? index : 0]?.texture;
    gl.activeTexture(unit);
    gl.bindTexture(gl.TEXTURE_2D, texture ?? null);
  };

  const began = performance.now();
  let frame = 0;
  // What the last frame drew from: a still picture is drawn again only when
  // its size or a uniform changes. A continuous one is drawn every frame.
  let drawn = "";
  const render = () => {
    frame = requestAnimationFrame(render);
    if (loading > 0) return;
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const width = Math.round(canvas.clientWidth * dpr);
    const height = Math.round(canvas.clientHeight * dpr);
    if (!continuous) {
      const state = `${width}x${height} ${Object.entries(uniforms)
        .filter(([, value]) => typeof value === "number")
        .join(" ")}`;
      if (state === drawn) return;
      drawn = state;
    }
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
    }
    gl.viewport(0, 0, width, height);
    if (pictures.length > 0) {
      bind(gl.TEXTURE0, uniforms.u_from);
      bind(gl.TEXTURE1, uniforms.u_to ?? uniforms.u_from);
    }
    const values: Uniforms = {
      ...uniforms,
      u_res: [width, height],
      u_time: (performance.now() - began) / 1000,
      u_dpr: dpr,
      u_image_res: imageSize,
    };
    for (const [name, value] of Object.entries(values)) {
      // GSAP keeps its own bookkeeping on the objects it tweens.
      if (typeof value !== "number" && !Array.isArray(value)) continue;
      const location = locate(name);
      if (location) upload(gl, location, value);
    }
    gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
  };
  render();

  return () => {
    cancelAnimationFrame(frame);
    for (const { picture } of pictures) picture.onload = null;
    gl.getExtension("WEBGL_lose_context")?.loseContext();
  };
}

export function Shader({
  ref,
  fragment,
  images = [],
  initial = {},
  continuous = false,
  className,
}: {
  ref?: Ref<ShaderHandle>;
  fragment: string;
  images?: string[];
  initial?: Uniforms;
  /** Draw every frame (a shader that moves on its own, in u_time). */
  continuous?: boolean;
  className?: string;
}) {
  const uniforms = useRef<Uniforms>(null);
  if (uniforms.current === null) uniforms.current = { ...initial };
  useImperativeHandle(ref, () => ({ uniforms: uniforms.current ?? {} }), []);

  const box = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  const [near, setNear] = useState(false);
  // The effect restarts on a new list, not on a new array of the same.
  const sources = images.join("\n");

  useEffect(() => {
    const element = box.current;
    // With reduced motion there is no canvas at all: what the owner renders
    // underneath (the picture, or the plain background) is what shows.
    if (
      !element ||
      window.matchMedia("(prefers-reduced-motion: reduce)").matches
    )
      return;
    const observer = new IntersectionObserver(
      ([entry]) => setNear(entry.isIntersecting),
      {
        rootMargin: "50% 0px",
      },
    );
    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    if (!near || !canvas.current || !uniforms.current) return;
    // Without WebGL, or if the GPU refuses the shader, whatever the owner
    // renders underneath stays in view.
    try {
      return start(
        canvas.current,
        fragment,
        sources ? sources.split("\n") : [],
        uniforms.current,
        continuous,
      );
    } catch (error) {
      console.error(error);
    }
  }, [near, fragment, sources, continuous]);

  return (
    <div ref={box} aria-hidden className={cn("pointer-events-none", className)}>
      {near && <canvas ref={canvas} className="block size-full" />}
    </div>
  );
}
