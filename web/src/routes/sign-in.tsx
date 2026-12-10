import { createFileRoute } from "@tanstack/react-router";

import { SignInPage } from "@/features/sign-in/sign-in-page";

// Opened by `imagine providers add openai login`, from the OAuth callback.
export const Route = createFileRoute("/sign-in")({
  head: () => ({ meta: [{ title: "Sign in · imagine" }] }),
  component: SignInPage,
});
