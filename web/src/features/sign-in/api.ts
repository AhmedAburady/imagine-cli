import { getJSON } from "@/lib/api";

// Why a sign-in failed, as the CLI names it; the terminal prints the details.
export type SigninReason = "state" | "denied" | "no-code" | "exchange" | "save";

export interface SigninStatus {
  // finishing: the CLI is exchanging the code for tokens and saving them.
  state: "finishing" | "signed-in" | "failed";
  reason?: SigninReason;
}

export const fetchSigninStatus = () => getJSON<SigninStatus>("/signin/status");
