import { useEffect, useRef, useState, type FormEvent } from "react";

import { APP_NAME, JSON_TYPE, LOGIN_PATH, LoginField, NEXT_QUERY, REMEMBER_ON } from "../../constants.ts";
import { FORM_TYPE, POST } from "../../lib/submit.ts";
import { Alert, AlertDescription, Button, Card, CardContent, CardHeader, CardTitle, Checkbox, Input, Label } from "@/ui";
import { AlertVariant } from "@/ui/constants";
import { LoginText } from "./text.ts";

const ROOT = "/";
const FieldId = { User: "login-user", Pass: "login-pass", Remember: "login-remember" } as const;

/** Where to go after sign-in: the address's next, only a path on this site. */
function nextOf(search: string): string {
  const n = new URLSearchParams(search).get(NEXT_QUERY) ?? "";
  return n.startsWith(ROOT) && !n.startsWith("//") ? n : ROOT;
}

/** The console's sign-in page (HM-182): no frame, no page JSON; POST /login answers JSON. */
export function Login({ fetchImpl = fetch }: { fetchImpl?: typeof fetch }) {
  const [user, setUser] = useState("");
  const [pass, setPass] = useState("");
  const [remember, setRemember] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const userRef = useRef<HTMLInputElement>(null);
  const passRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    document.title = `${LoginText.Heading} · ${APP_NAME}`;
    userRef.current?.focus();
  }, []);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    const body = new URLSearchParams({ [LoginField.Username]: user, [LoginField.Password]: pass, [LoginField.Next]: nextOf(location.search) });
    if (remember) body.set(LoginField.Remember, REMEMBER_ON);
    setBusy(true);
    let text = "";
    try {
      const res = await fetchImpl(LOGIN_PATH, { method: POST, headers: { Accept: JSON_TYPE, "Content-Type": FORM_TYPE }, body, credentials: "same-origin" });
      const a = (await res.json().catch(() => ({}))) as { ok?: boolean; location?: string; error?: string };
      if (a.ok) {
        location.assign(a.location || ROOT); // a full load: the new cookie and envelope are read
        return;
      }
      text = a.error || LoginText.Failed(res.status);
    } catch (err) {
      text = String(err);
    } finally {
      setBusy(false);
    }
    setError(text);
    setPass("");
    passRef.current?.focus();
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-[var(--page)] p-3 text-foreground">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <p className="text-sm text-muted-foreground">{APP_NAME}</p>
          <CardTitle>
            <h1 className="text-lg font-semibold">{LoginText.Heading}</h1>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <form className="space-y-3" onSubmit={(e) => void submit(e)}>
            {error && (
              <Alert variant={AlertVariant.Destructive} role="alert">
                <AlertDescription>{error}</AlertDescription>
              </Alert>
            )}
            <div className="space-y-1">
              <Label htmlFor={FieldId.User}>{LoginText.Username}</Label>
              <Input id={FieldId.User} ref={userRef} autoComplete="username" value={user} onChange={(e) => setUser(e.target.value)} required />
            </div>
            <div className="space-y-1">
              <Label htmlFor={FieldId.Pass}>{LoginText.Password}</Label>
              <Input id={FieldId.Pass} ref={passRef} type="password" autoComplete="current-password" value={pass} onChange={(e) => setPass(e.target.value)} required />
            </div>
            <div className="flex items-center gap-2">
              <Checkbox id={FieldId.Remember} checked={remember} onCheckedChange={(v) => setRemember(v === true)} />
              <Label htmlFor={FieldId.Remember}>{LoginText.Remember}</Label>
            </div>
            <Button type="submit" disabled={busy} className="w-full">
              {busy ? LoginText.Busy : LoginText.Submit}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
