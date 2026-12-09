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
    {
      src: "/landing/koi.webp",
      alt: "A koi fish swimming through neon rain above a night street in Tokyo",
    },
    {
      src: "/landing/fisherman.webp",
      alt: "An old fisherman in a yellow raincoat against a violet backdrop",
    },
  ] satisfies Picture[],
};

export const SKILL_INSTALL = "bunx skills add AhmedAburady/imagine-cli";

/** The edit, as it ran: one photo and one sentence. */
export const EDIT = {
  change:
    "Same alley, same framing, but at night in heavy rain: glowing violet and acid-lime neon signs with no readable words, wet reflective ground, the vending machines lit up",
  // The run, with the prompt above taken out: -p "<change>" goes first.
  flags: "-i alley2.png -s 2K -f alley2_night.png",
  before: {
    src: "/landing/alley2.webp",
    alt: "A narrow Tokyo alley at noon with white vending machines, potted plants and bicycles",
  },
  after: {
    src: "/landing/alley2_night.webp",
    alt: "The same alley at night in heavy rain, lit by violet and lime neon",
  },
};

/** The batch file as it ran, and the pictures it made. */
export const BATCH = {
  file: "shots.yaml",
  command: "imagine -p shots.yaml -s 2K",
  // Every entry in the file sets this.
  aspect: "3:4",
  entries: [
    {
      name: "astronaut",
      // How the page shows the entry: the gist of its prompt.
      example: "an astronaut in a soap bubble",
      prompt:
        "An astronaut floating inside a giant translucent soap bubble above a violet ocean at golden hour, cinematic wide photograph, vivid colour",
      seconds: 21.2,
      src: "/landing/batch-astronaut.webp",
      alt: "An astronaut in a soap bubble above a violet ocean",
    },
    {
      name: "whale",
      example: "a whale over the city at dawn",
      prompt:
        "A blue whale swimming through clouds above a quiet city at dawn, surreal matte painting, soft pink and violet sky",
      seconds: 17.3,
      src: "/landing/batch-whale.webp",
      alt: "A blue whale swimming through clouds above a city at dawn",
    },
    {
      name: "dancer",
      example: "a dancer in lime fabric",
      prompt:
        "A dancer mid-leap wrapped in flowing acid-lime fabric against a deep violet studio backdrop, high-speed flash photography",
      seconds: 14.8,
      src: "/landing/batch-dancer.webp",
      alt: "A dancer mid-leap in flowing acid-lime fabric",
    },
    {
      name: "tiger",
      example: "an origami tiger at a night market",
      prompt:
        "A white tiger made of folded paper origami walking through a neon-lit night market, macro photograph, shallow depth of field",
      seconds: 59.1,
      src: "/landing/batch-tiger.webp",
      alt: "A white origami tiger in a neon night market",
    },
    {
      name: "greenhouse_city",
      example: "a rooftop greenhouse in the rain",
      prompt:
        "A tiny glass greenhouse on a rooftop in Tokyo at night, full of glowing plants, rain, cinematic photograph",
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
  prompt:
    "a paper boat sailing on a rain puddle in a neon-lit city street at night, cinematic photograph",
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
