import { useContext, useState } from "react";

import type { Envelope } from "../api.ts";
import { LOGIN_PATH, LOGOUT_PATH } from "../constants.ts";
import { submitForm } from "../lib/submit.ts";
import { WritesContext } from "../lib/writes.tsx";
import { RoleLabel, UserText } from "../screens/login/text.ts";
import { Button } from "@/ui";
import { ButtonVariant } from "@/ui/constants";

/** The top bar's signed-in user: name, role and Sign out (HM-182). */
export function UserMenu({ user }: { user: NonNullable<Envelope["user"]> }) {
  const w = useContext(WritesContext);
  const [busy, setBusy] = useState(false);
  const signOut = async () => {
    setBusy(true);
    await submitForm(LOGOUT_PATH, [], w.csrf, w.fetchImpl); // whatever it answers, the login page is next
    location.assign(LOGIN_PATH);
  };
  return (
    <span className="flex items-center gap-2 text-sm" aria-label={`${UserText.SignedInAs} ${user.name}`}>
      <span className="font-medium">{user.name}</span>
      <span className="text-xs text-muted-foreground">{RoleLabel[user.role] ?? user.role}</span>
      <Button size="sm" variant={ButtonVariant.Ghost} disabled={busy} onClick={() => void signOut()}>
        {UserText.SignOut}
      </Button>
    </span>
  );
}
