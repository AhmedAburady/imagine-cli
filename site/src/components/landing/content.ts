/**
 * What the landing page shows from a terminal: the commands that made its
 * images and what imagine printed for them, copied from those runs. Only
 * output folders are shortened, so no one's home directory is on the page.
 */

export const INSTALL = "curl -fsSL https://imagine-cli.com/install.sh | sh";

/**
 * One run as imagine shows it: the live progress line (its header, and the
 * second each image finished, which drive the n/total pill, the bar and the
 * clock), then the table and the output folder it prints at the end.
 * Progress is the line alone.
 */
export type Progress = {
  header: string;
  done: number[];
};

export type Run = Progress & {
  table: string[];
  folder: string;
};

export type Picture = { src: string; alt: string };

/** The koi: one of the hero's pictures, and the close's. */
export const KOI: Picture = {
  src: "/landing/koi.webp",
  alt: "A koi fish swimming through neon rain above a night street in Tokyo",
};

export const HERO = {
  first: {
    command:
      'imagine -p "an astronaut in a soap bubble at golden hour" -a 4:5 -f bubble.png',
    run: {
      header: "Generating (gemini)",
      done: [15],
      table: [
        "╭────────────┬──────────────────────┬──────┬────────╮",
        "│ IMAGE      │ MODEL                │ TIME │ STATUS │",
        "├────────────┼──────────────────────┼──────┼────────┤",
        "│ bubble.png │ gemini-nano-banana-3 │ 15s  │ ok     │",
        "╰────────────┴──────────────────────┴──────┴────────╯",
      ],
      folder: "~/shots",
    } satisfies Run,
    image: { src: "/landing/bubble.webp", name: "bubble.png" },
  },
  // The same command back from history, with -n 3 typed on the end.
  more: {
    addition: " -n 3",
    run: {
      header: "Generating (gemini)",
      done: [14, 12, 11],
      table: [
        "╭──────────────┬──────────────────────┬──────┬────────╮",
        "│ IMAGE        │ MODEL                │ TIME │ STATUS │",
        "├──────────────┼──────────────────────┼──────┼────────┤",
        "│ bubble_1.png │ gemini-nano-banana-3 │ 14s  │ ok     │",
        "│ bubble_2.png │ gemini-nano-banana-3 │ 12s  │ ok     │",
        "│ bubble_3.png │ gemini-nano-banana-3 │ 11s  │ ok     │",
        "╰──────────────┴──────────────────────┴──────┴────────╯",
      ],
      folder: "~/shots",
    } satisfies Run,
    images: [
      { src: "/landing/bubble_1.webp", name: "bubble_1.png" },
      { src: "/landing/bubble_2.webp", name: "bubble_2.png" },
      { src: "/landing/bubble_3.webp", name: "bubble_3.png" },
    ],
  },
  /** The pictures the hero settles on: the astronaut and two others. */
  showcase: [
    {
      src: "/landing/bubble.webp",
      alt: "An astronaut floating in a soap bubble over a grassy cliff at golden hour",
    },
    KOI,
    {
      src: "/landing/fisherman.webp",
      alt: "An old fisherman in a yellow raincoat against a violet backdrop",
    },
  ] satisfies Picture[],
};

export const SKILL_INSTALL = "bunx skills add AhmedAburady/imagine-cli";

/** The edit: the photo, and the same photo after one sentence. */
export const EDIT = {
  before: {
    src: "/landing/alley2.webp",
    alt: "A narrow Tokyo alley at noon with white vending machines, potted plants and bicycles",
  },
  after: {
    src: "/landing/alley2_night.webp",
    alt: "The same alley at night in heavy rain, lit by violet and lime neon",
  },
};

/**
 * The batch file as it ran, and the pictures it made. The page shows the
 * gist of each prompt.
 */
export const BATCH = {
  file: "shots.yaml",
  command: "imagine -p shots.yaml -s 2K",
  entries: [
    {
      name: "astronaut",
      // How the page shows the entry: the gist of its prompt.
      example: "an astronaut in a soap bubble",
      seconds: 21.2,
      src: "/landing/batch-astronaut.webp",
      alt: "An astronaut in a soap bubble above a violet ocean",
    },
    {
      name: "whale",
      example: "a whale over the city at dawn",
      seconds: 17.3,
      src: "/landing/batch-whale.webp",
      alt: "A blue whale swimming through clouds above a city at dawn",
    },
    {
      name: "dancer",
      example: "a dancer in lime fabric",
      seconds: 14.8,
      src: "/landing/batch-dancer.webp",
      alt: "A dancer mid-leap in flowing acid-lime fabric",
    },
    {
      name: "tiger",
      example: "an origami tiger at a night market",
      seconds: 59.1,
      src: "/landing/batch-tiger.webp",
      alt: "A white origami tiger in a neon night market",
    },
    {
      name: "greenhouse_city",
      example: "a rooftop greenhouse in the rain",
      seconds: 19.8,
      src: "/landing/batch-greenhouse_city.webp",
      alt: "A glowing glass greenhouse on a Tokyo rooftop in the rain",
    },
  ],
};

/**
 * One prompt, three models, picked by flag. OpenAI's answer was portrait;
 * the page shows a square crop of it, like the other two.
 */
export const PROVIDERS = {
  models: [
    {
      provider: "Gemini",
      model: "gemini-nano-banana-3",
      flag: "-m nb3",
      seconds: 9,
      src: "/landing/boat_nb3.webp",
    },
    {
      provider: "Gemini",
      model: "gemini-nano-banana-2.1",
      flag: "-m flash",
      seconds: 13,
      src: "/landing/boat_flash.webp",
    },
    {
      provider: "OpenAI",
      model: "gpt-image-2.5-flare",
      flag: "--provider openai",
      seconds: 23,
      src: "/landing/boat_openai.webp",
    },
  ],
  alt: "A paper boat on a rain puddle in a neon-lit street at night",
};

/**
 * A coding agent at work, in a desktop app's session: written for the page;
 * the command and the picture are a real run (it took 14 seconds).
 */
export const AGENT = {
  project: "launch-site",
  session: "Launch post header",
  ask: "Add a header image to the launch post",
  skill: "imagine-cli",
  // The run as the agent made it, with the prompt left out.
  command: "imagine -p … -a 16:9 -o posts/launch -f header.png",
  seconds: 14,
  reply: "Done. It's in posts/launch/header.png at 16:9.",
  model: "Opus 5.5",
  image: {
    src: "/landing/header.webp",
    alt: "A brutalist concrete greenhouse glowing with violet light at dusk in the rain",
  },
};

/**
 * Recipes: one photo of a cook and what the three official recipes made of
 * it, each a real run (`imagine -i kitchen.png --recipe <name>`) with the
 * time it took. Layers is full-canvas, so its pictures stack back into the
 * photo: the background first, then each cut-out where it stood.
 */
export const RECIPES = {
  photo: {
    src: "/landing/recipe-kitchen.webp",
    alt: "A man in a violet hoodie cooking at night, reading a recipe book in one hand and stirring a pan with the other",
  },
  layers: {
    seconds: 99,
    pictures: [
      {
        src: "/landing/recipe-layers-1.webp",
        alt: "Layer 1: the empty kitchen",
      },
      { src: "/landing/recipe-layers-2.webp", alt: "Layer 2: the laptop" },
      { src: "/landing/recipe-layers-3.webp", alt: "Layer 3: the cook" },
      {
        src: "/landing/recipe-layers-4.webp",
        alt: "Layer 4: the pan and its steam",
      },
      {
        src: "/landing/recipe-layers-5.webp",
        alt: "Layer 5: the cutting board",
      },
    ],
  },
  depth: {
    seconds: 66,
    src: "/landing/recipe-depth.webp",
    alt: "A depth map of the kitchen: red up close, through yellow and green, to blue past the window",
  },
  normals: {
    seconds: 72,
    src: "/landing/recipe-normals.webp",
    alt: "A surface normal map of the kitchen in pink, green and blue",
  },
};

/**
 * The poster `--svg` gave back for a picture of a paper airplane, layer by
 * layer, in its own 900 × 1200 coordinates: two pictures, and the circle,
 * the path and the type as the SVG has them. `box` is each item's
 * selection box, as an editor would draw it.
 */
export const SVG_POSTER = {
  width: 900,
  height: 1200,
  alt: "A lime poster of a paper airplane folded from a dot-matrix printout, trailing a pink dashed loop, with the word imagine",
  background: { src: "/landing/svg-background.webp" },
  airplane: {
    src: "/landing/svg-airplane.webp",
    box: { x: 330, y: 247, width: 503, height: 426 },
  },
  circle: {
    cx: 806,
    cy: 93,
    r: 44,
    fill: "#7e22fb",
    box: { x: 757, y: 44, width: 98, height: 98 },
  },
  path: {
    d: "M 68 914 C 175 910, 286 845, 348 745 C 384 690, 358 615, 290 615 C 228 615, 208 672, 224 714 C 242 758, 325 762, 392 732 C 435 712, 462 686, 478 660",
    stroke: "#f774ce",
    width: 11.5,
    dash: "23 15",
    box: { x: 62, y: 605, width: 422, height: 318 },
  },
  text: {
    value: "imagine",
    x: 48,
    y: 1146,
    size: 136,
    tracking: -8.5,
    fill: "#111111",
    offset: "#7e22fb",
    box: { x: 44, y: 1031, width: 508, height: 152 },
  },
};
