# Fork ADR 0001: console posts answer in JSON

## Status

Accepted for the fork's Go runner line (`port/go-runner`), 2026-12-22, task HM-103. A fork decision: upstream's ADRs are numbered without the `fork-` prefix.

## Context

Upstream's console (ADR 0010) writes through HTML forms. A post to `/settings/...` or `/act/...` checks the session, the form token, the origin and the values, writes, audits, and answers with a 303 redirect and a flash cookie, a confirm page, or the page drawn again with its errors (422, or 409 for a stale hold). The fork's React console draws every page from its JSON twin (`docs/fork-console-api.md`) and has no HTML of those answers to show. It needs the same answers as data.

Two ways were open: a second write API beside upstream's, or the same handlers with a JSON answer. A second API would copy the checks, the guards and the audit, and drift from them.

## Decision

The React console posts upstream's own forms, urlencoded, with the page's form token in `csrf`, and sends `Accept: application/json`. One seam (S41, `forkPostRequest` at the top of the POST branch of `console()`) wraps such a request; the handler runs unchanged and only its answer is translated:

- a 303 becomes `200 {ok: true, location, flash, flash_bad}`, the flash read from the cookie the handler set (the cookie is still set);
- a confirm step drawn with 200 becomes `{ok: false, confirm}`;
- a page drawn again with 422 or 409 becomes `{ok: false, status, error, page}`, the page being the envelope of that page with the entered values and the errors; a stale hold keeps its `confirm` with `stale: true`;
- a plain-text refusal (401, 403, 404, 405) becomes `{ok: false, status, error}`.

The contract is in `docs/fork-console-api.md`, section "Writes".

## What does not change

- The checks: session, form token, same origin, `Sec-Fetch-Site`, reserved keys, value bounds, the confirm steps, the audit rows. A JSON post is refused exactly where a form post is (tests in `fork_post_json_test.go`).
- A form post without the JSON `Accept` header gets upstream's HTML answers, byte for byte (`TestForkPostFormUnchanged`).
- Request bodies stay urlencoded forms: a JSON body is not read as a form and is refused.
- The classic HTML console (`?classic=1`, `fork_console = classic`) keeps working.
