import { loginHref } from "../constants.ts";
import { currentHref } from "../router.ts";
import { SignInText } from "../screens/login/text.ts";

/** A read-only hint followed by the Sign in link, which comes back to this address (HM-182). */
export function SignInNote({ text, link = SignInText.Link }: { text: string; link?: string }) {
  return (
    <>
      <span>{text}</span> <a href={loginHref(currentHref())}>{link}</a>
    </>
  );
}
