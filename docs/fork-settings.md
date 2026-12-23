# Fork settings on the Go runner

The fork's own settings live on one page, `/settings/fork` (the "Fork" tab of the console's Settings), apart from upstream's Limits page. Upstream's Limits page takes number inputs only and hides any key with `url` in its name, so the fork's choices and addresses could not live there.

## Adding a setting

One registry entry and one `Defaults` line, in the same `init()` of the area's own fork file (`go/internal/hm`):

```go
func init() {
	Defaults["my_key"] = "off"
	ForkRegisterSetting(ForkSetting{Key: "my_key", Group: "My area", Label: "My switch", Help: "What it does.",
		Kind: ForkChoice, Options: []ForkOption{{"off", "Off"}, {"on", "On"}}})
}
```

- **Kinds:** `switch` (`0` or `1`), `int` (ASCII digits within `Min`..`Max`), `choice` (one of `Options`), `url` (`http` or `https`, no spaces, quotes or query, trailing `/` removed; empty only with `AllowEmpty`). A value has at most 64 characters.
- **Danger:** a setting with `Danger: true` asks to confirm before it saves.
- `ForkRegisterSetting` panics on a duplicate key or a key missing from `Defaults` (a programming error the tests catch). The `Defaults` line must come first in the same `init()`: Go runs the files' `init()`s in file name order.

## One check for the console and the command line

`ForkCheckSetting(key, value)` is the only rule. Upstream's `SetCfg` calls it for every registered key through one seam (`checkForkCfg`, seam S46), so `hivemill config KEY VALUE` and the console refuse the same values with the same message, and both store the cleaned value.

## The page

- **GET `/settings/fork`:** the groups and their rows (value, whether it differs from the default, the `hivemill config` command), and the group "Replaced by the Go runner": main's seven Automation switches (`lead_parking`, `lead_less_dispatch`, `review_autospawn`, `coder_ci_handoff`, `prcheck_required`, `risk_tiers`, `mech_merge`), each with one sentence on what upstream does instead. They have no key on the Go runner. The JSON twin carries the page model at `page.Console.Fork`; the form token is only in the envelope's `csrf` when signed in. A browser without the React console gets a small read-only page (`assets/obs/fork/settings_fork.html`) with the command for each row and the way back: `hivemill config fork_console react`.
- **POST `/settings/fork`** with `csrf`, `key`, `value` and, for a Danger setting, `confirm=yes`. It runs after upstream's checks in `console()`, unchanged: same origin (else 403), signed in (else 401), the form token (else 403). Then:
  - a key that is not registered: 403;
  - a value `ForkCheckSetting` refuses: 422, the page again with the row's error and the value entered; nothing saved;
  - a Danger setting without `confirm=yes`: the confirm step (upstream's `setConfirm`; in JSON the confirm answer of `docs/fork-console-api.md` "Writes");
  - otherwise `SetCfg`, then `consoleAudit` (event `console.change` with the old and new value; a key with a secret word such as `url` is logged by name only, as upstream does), then 303 to `/settings/fork?saved=1#set-KEY`.

## In the console

The React console draws the page as the tab "Fork" of Settings (`web/app/src/screens/settings/Fork.tsx`), after upstream's tabs:

- each group with its title and help, then one row per setting: label, key, help, the current value and "default" or "default: X", and the control of its kind (a switch posts `0` or `1`, a number field with the registry's bounds, a select with the option labels, an address field);
- signed in, each row has its own Save, posted through the console's form writer with the token; it stays disabled until the value changes. A refused value shows the server's message under the row (announced as an alert) and keeps what was typed; a Danger setting opens the confirm dialog. After a save, focus returns to the row's control;
- signed out, the controls are disabled, there is no Save, and each row shows its `hivemill config` command;
- the "Replaced by the Go runner" group lists the seven old switches read-only, each with what replaced it.

## Registered so far

| Key | Group | Kind | Registered in |
|---|---|---|---|
| `console_sign_in` | Console and links | choice: `off` (default, open console), `on` | `fork_settings_set.go` |
| `tsr_web_url` | Console and links | url, may be empty | `fork_settings.go` |
| `fork_sidebar_width` | Console and links | int 200..480, default 240 | `fork_settings_console.go` |
| `fork_theme` | Console and links | choice: `light`, `dark`, `gray` (default) | `fork_settings_console.go` |

## Seams

`docs/fork-seams.md` S50 (the `Fork` field of `consoleView`), S51 (the POST route), S52 (the GET route), S53 (the README link), plus S46 (`SetCfg`).
