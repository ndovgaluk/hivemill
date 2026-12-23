# Console sign-in with users

The console (`hivemill obs`) can ask for a username and a password before it shows anything. Story [HM-177] (children HM-178 to HM-184).

## What it is and why

- **Off by default.** With `console_sign_in` off, the console stays open, as before: every page is readable and every setting can be changed by anyone who reaches its address ([ADR 0010](adr/0010-obs-console-writes.md), fork amendment).
- **On:** every page and every data address needs a signed-in user. A browser without a session lands on the login page; a program gets `401 {"error":"sign in"}`.
- **Two roles.** `admin` and `super_admin` can do the same things, with one difference: only a super admin opens the Users page and manages users.
- **Username and password only.** Google sign-in and Cloudflare Turnstile need an HTTPS name; the console runs on a bare home-network address, so neither is built (owner decision, 2026-12-23).

## Setup

On the factory's machine:

```
hivemill console user add {name} --role super_admin   # asks for the password (no echo); 10 to 128 characters
hivemill config console_sign_in on
```

- `console_sign_in on` is refused until an enabled super admin exists: "create a super admin first: hivemill console user add NAME --role super_admin". The same rule applies on the Settings page.
- Switch it off again with `hivemill config console_sign_in off`, or on the Settings page.
- Other commands: `hivemill console user passwd {name}` (sets a new password and clears a lock) and `hivemill console user list`.
- A name is 3 to 64 of `a-z 0-9 . _ @ -`, so an email address such as `ann@example.com` is a valid name.
- **Other machines that read the status API** (a hub's peers): set the secret `obs_reader_token` on the API keys page of every factory. The console's hub sends its own token to its peers. The herdr dashboard sends the token in `HIVEMILL_OBS_TOKEN` when that variable is set. Programs on the factory's own machine read `/api/obs/...` without a token.

**Fallback:** with sign-in on and no users file (`users.json` missing or empty), the console falls back to upstream's link-only mode. Pages are readable, and changes need the one-time link from `hivemill console login`. The owner cannot get there from the UI: switching sign-in on needs a super admin, the first user must be a super admin, and the last enabled super admin cannot be removed. Deleting the file takes access to the machine, and the machine already has the one-time link.

## How to use it

- **Sign in:** the login page asks for the username and password. "Keep me signed in on this browser" keeps the session for 10 years instead of 12 hours. The password is never stored in the browser.
- **Sign out:** the button next to your name in the top bar, or in the Settings account block.
- **Account block** (Settings, "Signed in · Account"):
  - **Change my password:** your current password, then the new one. Your other sessions end; this one stays.
  - **Stop staying signed in** (shown when this browser is remembered): ends your remembered sessions on every browser. This browser becomes a normal 12-hour session.
- **Users page** (Settings → Users, super admin only):
  - The table shows the name, role, state (Active, Disabled, Locked) and created date.
  - Each row can change the role, disable or enable the user, set a new password (which also clears a lock) and delete the user (after a confirm step).
  - Rules:
    - The last enabled super admin cannot be deleted, disabled or made an admin ("the last super admin stays").
    - Nobody can delete or disable themselves ("not on yourself").
    - The first user added must be a super admin.
  - A changed role, a disable, a new password and a delete end every session of that user at once.
- **The one-time link** (`hivemill console login` on the machine) still works and signs in as `owner`, a super admin. It is the way back in.

## Protection

- **Lockout:** five wrong passwords in a row lock that user for 15 minutes. While locked, every try answers "Too many tries. Wait {n} minutes." and the password is not checked. A right password clears the count.
- **Per address:** at most 10 sign-in tries a minute and 120 requests without a session a minute. Over that the answer is "Too many requests." with `Retry-After`. The counters live in memory and start again when the server restarts.
- **Same answer for every failure:** an unknown name, a wrong password and a disabled user all answer "Wrong username or password.", and an unknown name costs one password hash too.
- **Storage:** users and password hashes (PBKDF2-SHA256, 600000 rounds) live in `users.json` next to `sessions.json` in the console folder (folder 0700, file 0600), never in `factory.db`. A damaged file lets nobody in.
- **Logged events:**
  - `console.login`: the name, or `owner` for the link.
  - `console.login_failed`: the name tried, the address and why (password, unknown, disabled, locked).
  - `console.locked`
  - `console.change`: the signed-in user's name as `by`.

  No event holds a password, a hash or a session value.

## How to check it

On a trial home, never the live one. `scripts/fork-dev.sh {trial home}` runs a dev console on it; `HM` below is `hivemill` with `FACTORY_HOME` set to that trial home.

1. `HM console user add {name} --role super_admin`, then `HM config console_sign_in on`.
2. `curl -s -o /dev/null -w '%{http_code}\n' -H 'Accept: text/html' http://127.0.0.1:{port}/tasks` prints `302` (to `/login?next=%2Ftasks`).
3. `curl -s http://127.0.0.1:{port}/api/fork/v1/page/tasks -H 'X-Forwarded-For: 192.0.2.1'` prints `{"error":"sign in"}`.
4. In a browser:
   - open the console: the login page shows;
   - a wrong password shows "Wrong username or password.";
   - the right one lands on the page you asked for, with your name and Sign out in the top bar;
   - Settings → Users: add an admin;
   - sign in as that admin in a private window: there is no Users tab.

The tests, through the real handler, the CLI or the React screens:

| Task | Tests |
|---|---|
| HM-178 | `TestForkAuthStoreHash`, `TestForkAuthStoreUsers` (`go/internal/hm`); `TestForkConsoleUserAddList`, `TestForkConsoleUserOwnerOnly` (`go/cmd/hivemill`) |
| HM-179 | `TestForkAuthGateRefuses`, `TestForkAuthGateLetsThrough`, `TestForkAuthLogin`, `TestForkAuthRemember`, `TestForkAuthEnvelopeAndAudit`, `TestForkAuthDisabledUserSignedOut`, `TestForkAuthSignInNeedsSuper`; `TestForkConsoleSignInNeedsSuper` (`go/cmd/hivemill`) |
| HM-180 | `TestForkAuthLockout`, `TestForkAuthLoginRateLimit`, `TestForkAuthMachineReaders` |
| HM-181 | `TestForkAuthUsersSuperAdmin`, `TestForkAuthUsersAdminRefused`, `TestForkAuthUsersLastSuper`, `TestForkAuthUsersResetRevokes`, `TestForkAuthAccountPassword`, `TestForkAuthAccountForget`; the `settings-users` fixture in `TestForkScreenFixtures` |
| HM-182 | `src/__tests__/screens/Login.test.tsx`; "a 401 page answer navigates to the login path with next" in `src/__tests__/shell.test.tsx` |
| HM-183 | `src/__tests__/screens/settings/Users.test.tsx` |

## Troubleshooting

- **Locked out, or the password is forgotten:**
  - On the machine, `hivemill console login` prints a one-time link that signs in as `owner` (a super admin). Set a new password on the Users page.
  - Or run `hivemill console user passwd {name}`.
  - As a last resort, run `hivemill config console_sign_in off`.
- **"Too many tries. Wait {n} minutes.":** that user is locked after five wrong passwords. Wait, or have a super admin set a new password (which clears the lock).
- **"Too many requests.":** the address sent too many sign-in tries or requests without a session in a minute. Wait a minute.
- **A tool gets 401:**
  - A program on another machine needs `Authorization: Bearer {obs_reader_token}`, and only for `GET` under `/api/obs/` or `/api/portfolio`.
  - A program on the same machine needs no token, unless its requests pass a proxy that adds `X-Forwarded-For`.
  - Other addresses need a signed-in session.

## Limits

- No Google sign-in and no Cloudflare Turnstile (an HTTPS name is required; owner decision, 2026-12-23).
- No HTTPS: the console is for the home network only, and passwords travel unencrypted inside it.
- The hub-only server (`hivemill obs --hub`) is not gated.
- No self-registration, no password reset by email, no two-step codes.
- The per-address counters are in memory only.
- The fallback with sign-in on and no users file is upstream's link-only mode (see Setup).

## Implementation report

| Task | Delivered |
|---|---|
| HM-178 | `users.json` store with PBKDF2 hashing (`fork_auth_store.go`); CLI `hivemill console user add|passwd|list` (`fork_console_user_cmd.go`, seam S279) |
| HM-179 | The gate after `obsGuard`, `GET`/`POST /login`, sessions with a user and "Keep me signed in" (10 years), the session cookie on `/`, `user` in the page envelope, the user as the audit actor, the super-admin check before sign-in on (`fork_auth.go`, seams S280–S289) |
| HM-180 | Lockout, per-address limits, `console.login_failed` and `console.locked`, machine readers with loopback or `obs_reader_token`, the token in the hub and the herdr dashboard, `xfwd` in the Vite proxy (`fork_auth_limit.go`, seams S290–S294) |
| HM-181 | `/settings/users` and `/settings/account` with their guards, the users tab and actions only for a super admin, the `settings-users` fixture (`fork_auth_users.go`, seams S295–S296) |
| HM-182 | React login screen, 401 to `/login?next=`, name, role and Sign out in the top bar, "Sign in" links instead of the `hivemill console login` hints |
| HM-183 | React Users page and the account forms (change my password, stop staying signed in) |

Decisions taken while building, beyond the HM-177 contract:

- The gate needs `users.json` as well as `console_sign_in` on (HM-179). Without users the console falls back to link-only mode. Accepted by the planning session.
- The first user added on the Users page must be a super admin (HM-181).

Test results as run are in the comments of each task and of HM-177.
