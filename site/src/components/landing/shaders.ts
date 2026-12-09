/**
 * The landing page's two effects, run by shader.tsx. Both draw dots on the
 * brand's ink.
 */

/**
 * The hero's backdrop: halftone clouds in violet. Noise drifts over an 8px
 * grid of round dots on ink, and each dot grows with the light where it
 * sits.
 */
export const DOT_FIELD = /* glsl */ `
void main() {
  vec2 frag = gl_FragCoord.xy;
  float cell = 8.0 * u_dpr;
  vec2 centre = (floor(frag / cell) + 0.5) * cell;
  vec2 uv = centre / u_res;
  float t = u_time * 0.25;

  float light = noise(uv * vec2(2.0, 1.5) + vec2(t, t * 0.4)) * 0.65 + noise(uv * 4.0 - t) * 0.35;
  light = smoothstep(0.5, 0.92, light);

  float radius = cell * mix(0.06, 0.28, light);
  float spot = 1.0 - smoothstep(radius - 0.6 * u_dpr, radius + 0.4 * u_dpr, length(frag - centre));

  vec3 violet = vec3(0.545, 0.173, 1.0);
  gl_FragColor = vec4(mix(vec3(0.039), violet, spot * mix(0.25, 0.75, light)), 1.0);
}
`;

/**
 * An image condensing out of dots. At u_reveal 0 it is an even field of
 * small violet dots; as u_reveal rises, cells switch on in a noisy sweep
 * and take the picture's colour, sized by its brightness; the last stretch
 * fades the dots into the picture, so at 1 it is the image exactly.
 */
export const DOT_REVEAL = /* glsl */ `
uniform float u_reveal;

void main() {
  vec2 frag = gl_FragCoord.xy;
  float cell = 8.0 * u_dpr;
  vec2 id = floor(frag / cell);
  vec2 center = (id + 0.5) * cell;

  vec3 colour = picture(center / u_res);
  float light = dot(colour, vec3(0.299, 0.587, 0.114));

  float order = noise(id * 0.07) * 0.65 + hash(id) * 0.35;
  float on = smoothstep(order, order + 0.2, u_reveal * 1.25);

  float radius = 0.16 + on * mix(0.16, 0.5, light);
  float spot = 1.0 - smoothstep(radius - 0.08, radius, length(frag - center) / cell);

  vec3 violet = vec3(0.545, 0.173, 1.0);
  vec3 dots = mix(vec3(0.039), mix(violet, colour, on), spot * mix(0.55, 1.0, on));

  float settle = smoothstep(0.72, 1.0, u_reveal);
  gl_FragColor = vec4(mix(dots, picture(frag / u_res), settle), 1.0);
}
`;

/**
 * One picture burning into the next, in pixels. The old picture burns
 * through in spreading holes (layered noise, the bottom catching first);
 * ahead of the burn it chars and flame tongues lick upward, behind it the
 * edge glows, dithered through the brand's fire (lime where it is hottest,
 * then pink, then violet), and the new picture shows through. u_progress
 * runs 0 (the old picture, its lowest cells already charring, so the burn
 * shows at once) to 1 (the new one, exactly); u_blank 1
 * burns in from ink instead of an old picture.
 */
export const FIRE_DITHER = /* glsl */ `
uniform float u_progress;
uniform float u_blank;

// 4x4 ordered dither, 0 to 1.
float bayer2(vec2 a) {
  a = floor(a);
  return fract(a.x / 2.0 + a.y * a.y * 0.75);
}
float bayer4(vec2 a) {
  return bayer2(0.5 * a) * 0.25 + bayer2(a);
}

// Layered noise, 0 to about 1.
float fbm(vec2 p) {
  float value = 0.0;
  float weight = 0.5;
  for (int octave = 0; octave < 4; octave++) {
    value += weight * noise(p);
    p *= 2.03;
    weight *= 0.5;
  }
  return value / 0.9375;
}

// The fire's colours, dithered: heat 1 is the hottest.
vec3 flame(float heat, vec2 id, vec3 under) {
  float level = heat * 3.0;
  float band = floor(level);
  float pick = fract(level) > bayer4(id) ? band + 1.0 : band;
  if (pick >= 3.0) return vec3(0.875, 1.0, 0.18);
  if (pick >= 2.0) return vec3(1.0, 0.478, 0.851);
  if (pick >= 1.0) return vec3(0.545, 0.173, 1.0);
  return under;
}

void main() {
  vec2 frag = gl_FragCoord.xy;
  float cell = 8.0 * u_dpr;
  vec2 id = floor(frag / cell);
  vec2 center = (id + 0.5) * cell;
  vec2 uv = frag / u_res;
  vec2 cuv = center / u_res;

  // When each cell catches: noisy holes that drift up, the bottom first.
  float holes = fbm(cuv * vec2(4.0, 3.0) + vec2(0.0, -u_time * 0.35));
  float order = mix(holes, cuv.y, 0.35);
  // At 0 the lowest cells are already charring, so the burn shows from its
  // first frame; at 1 nothing is left burning.
  float front = u_progress * 1.2 - 0.05;
  float d = front - order;

  // Flame tongues reach ahead of the burn, flickering upward.
  float reach = 0.1 * fbm(vec2(cuv.x * 8.0, cuv.y * 4.0 - u_time * 3.0));
  float embers = 0.12;

  vec3 ink = vec3(0.039);
  vec3 before = u_blank > 0.5 ? ink : picture(uv);
  vec3 coarseBefore = u_blank > 0.5 ? ink : picture(cuv);
  vec3 after = nextPicture(uv);
  vec3 coarseAfter = nextPicture(cuv);

  vec3 colour;
  if (d < -reach - 0.04) {
    colour = before;
  } else if (d < -reach) {
    // About to catch: charred.
    colour = mix(coarseBefore, ink, 0.55);
  } else if (d < 0.0) {
    // The flames: hottest at the burn, cooling to their tips.
    colour = flame(1.0 + d / max(reach, 0.001), id, mix(coarseBefore, ink, 0.55));
  } else if (d < embers) {
    // The burning edge, cooling into the new picture.
    colour = flame(1.0 - d / embers, id, coarseAfter);
  } else {
    colour = d < embers + 0.03 ? coarseAfter : after;
  }
  gl_FragColor = vec4(colour, 1.0);
}
`;
