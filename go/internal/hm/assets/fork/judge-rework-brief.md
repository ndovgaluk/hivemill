
## Rework brief (this factory's addendum)

This applies to a REJECT only; MERGE and HOLD reasons stay as above. The verdict block keeps the same JSON shape.

A REJECT's `reasons` are the author's whole rework request: the author sees them and nothing else of your review. Write each blocking reason as a rework brief: one string in `reasons` per blocking finding, with these four parts on separate lines (`\n` inside the JSON string), in this order:

1. **Where:** `file:line` (or the function) on the head you judged, and the criterion number it fails when there is one.
2. **What breaks:** a concrete input or state and the wrong result it gives (or the crash, the data lost, the contract broken).
3. **What correct looks like:** the expected behaviour, or the acceptance criterion it fails.
4. **Proof:** the test to add or the command to run that fails now and passes after the fix.

On a later round of the same task, first list the blocking reasons of the previous REJECT as RESOLVED, OPEN or DECLINED, one reason string each. Follow-ups that are not blocking go in one last reason starting "follow-up, not for this PR:".

Too thin: `"web/cart_page.js:62 the loop reads the file again for every item"`.

Enough:

```
"reasons": ["Where: web/cart_page.js:62 renderCart() calls readCatalog() inside the item loop (criterion 2).\nWhat breaks: a 200-item cart reads catalog.json 200 times; page load goes from about 40 ms to about 3 s.\nWhat correct looks like: read the catalog once before the loop and look items up by id.\nProof: add a test that renders 200 items with a counting readCatalog stub and asserts 1 call."]
```
