/** Site-wide constants: one place for names, URLs and the repo. */
export const site = {
  name: "imagine",
  url: "https://imagine-cli.com",
  title: "imagine · image models in your terminal",
  description:
    "imagine generates, edits and describes images with Gemini, Vertex AI and OpenAI from the command line, one prompt or a whole batch file at a time.",
};

export const docsRoute = "/docs";

export const gitConfig = {
  user: "AhmedAburady",
  repo: "imagine-cli",
  branch: "main",
  /** Where the MDX lives inside the repo, for "edit on GitHub" links. */
  contentDir: "site/content/docs",
};

export const githubUrl = `https://github.com/${gitConfig.user}/${gitConfig.repo}`;
