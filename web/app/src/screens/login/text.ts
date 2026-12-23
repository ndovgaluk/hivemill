import { Role, type RoleName } from "../../constants.ts";

export const LoginText = {
  Heading: "Sign in",
  Username: "Username",
  Password: "Password",
  Remember: "Keep me signed in on this browser",
  Submit: "Sign in",
  Busy: "Signing in…",
  Failed: (status: number) => `Sign-in failed (${status}).`,
} as const;

/** The top bar's role label. */
export const RoleLabel: Record<RoleName, string> = { [Role.Admin]: "Admin", [Role.Super]: "Super admin" };

export const UserText = { SignOut: "Sign out", SignedInAs: "Signed in as" } as const;

/** The hint where a read-only list waits for a session: the words before the Sign in link. */
export const SignInText = { Link: "Sign in", Ended: "Your session ended." } as const;
