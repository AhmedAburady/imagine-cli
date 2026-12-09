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
