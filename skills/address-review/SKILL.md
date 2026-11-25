---
name: address-review
description: Addresses one review comment from a review.html report and marks it fixed in the file. Selects comments at medium severity or higher by default. The user can adjust the minimum severity. Deletes the report when nothing remains to address. Use when the user asks to address, fix, or work through a finding or comment from review.html or a code review report.
---

# Address Review

Fix one review comment per run, so the change stays reviewable. The report is an artifact. The fix belongs in the source.

## Definitions

- **Comment** — one `<div class="comment-card">` in the report. Its `data-mark-id` (a UUID plus a sequence suffix such as `...#0`) identifies it on disk and in browser storage.
- **Marked** — the card has `data-mark="fixed"` or `data-mark="ignored"`, or its id has an entry in the viewer's `localStorage`.

## Steps

1. **Locate the report.** Use `review.html` at the repository root unless the user names another path. Confirm it is a session detail viewer by checking for `data-comment-card`.

2. **List the comments.** The file is large, so script it rather than reading it whole:

   ```bash
   python3 - <<'PY'
   import re, html
   s = open('review.html', encoding='utf-8').read()
   path = None
   def attr(attrs, name):
       hit = re.search(name + r'="([^"]*)"', attrs)
       return hit.group(1) if hit else '?'
   cards = re.compile(r'<span class="file-path">(.*?)</span>|<div class="comment-card"([^>]*)>(.*?)<div class="comment-actions">', re.S)
   for m in cards.finditer(s):
       if m.group(1):
           path = html.unescape(m.group(1))
           continue
       attrs, body = m.group(2), m.group(3)
       if 'data-mark=' in attrs:
           continue
       lines = re.search(r'<span class="comment-lines sr-only">([^<]*)</span>', body)
       content = re.search(r'<div class="comment-content">(.*?)</div>', body, re.S)
       text = html.unescape(re.sub('<[^>]+>', '', content.group(1))).strip() if content else ''
       print(attr(attrs, 'data-severity'), attr(attrs, 'data-category'), path, lines.group(1) if lines else '?', attr(attrs, 'data-mark-id'), sep='\t')
       print('   ', text[:300].replace('\n', ' '))
   PY
   ```

3. **Choose one comment.** The minimum severity defaults to `medium`. Take `critical`, `high`, and `medium` comments and ignore `low`. Raise the minimum when the user names a higher severity, or lower it when they ask to include `low`. Use the comment the user names, even below the minimum. Otherwise choose by severity, then category (`bug` and `security` before `performance`, `maintainability`, `documentation`, and `style`), then a self-contained change you can verify locally. Skip comments that need a redesign, a live cluster, or credentials, and say why.

4. **Read the comment.** Extract `comment-content`, the `Existing Code` panel, and any `Suggested Change` panel. Record the mark id, source path, and line range.

5. **Verify against the code.** Find the code the comment describes and compare it with the current source, because the `Existing Code` snippet can be stale. If the code already has the fix, report the stale comment and return to step 3. A suggested change is a proposal, not a patch. Adapt it to the surrounding code and the repository's conventions.

6. **Implement the fix.** Make the smallest change that resolves the comment. Follow the repository's instructions and prose rules. Do not fix other comments.

7. **Bump the version** when the repository tracks a version for its output. Bump once per branch, not once per comment. Find the documented version source and its bump levels, then apply the level the branch's change calls for. Skip the bump when the branch already has one covering its work or the repository has no version.

8. **Verify.** Read the testing rules, such as `docs/testing.md`. Test the affected package and build the whole project. Add or adjust tests when the comment describes untested or wrongly tested behavior. Report a pre-existing failure as unrelated and show why.

9. **Mark the comment fixed.** Edit only the matching card. Do not regenerate the report. Add `data-mark="fixed"` to its `comment-card` tag. Replace its hidden chip `<span class="comment-badge mark-chip" data-mark-chip hidden></span>` with `<span class="comment-badge mark-chip mark-fixed" data-mark-chip>fixed</span>`. Keep the rest unchanged. Match the full `data-mark-id`, not the snippet or file path, because several comments can share a file. The viewer hides marked cards by default.

   The viewer also replays browser marks from `localStorage` after load. That replay overrides the file. Remove this comment's `ocr-viewer-marks:<page path>` entry when the browser stored it as `ignored` or cleared it.

10. **Delete the report once no unmarked comment with severity `medium` or higher remains.** Keep it when the user asked to include `low` and unmarked `low` comments remain.

11. **Report** the mark id, severity, category, and source path. Also report what changed, the version bump or why none was needed, the verification result, whether you marked the card fixed, and whether you deleted the report.

## Blocking behavior

- **No report** — say there is nothing to address and stop.
- **No unmarked comment with severity `medium` or higher remains** — delete the report and stop. Keep it if the user included `low` and unmarked `low` comments remain.
- **Verification cannot run** — name the command that could not run and why, and report the comment as addressed but unverified.
