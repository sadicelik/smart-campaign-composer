# AI sessions

Exports of the Claude Code sessions used to build this project (`/export` in Claude Code). Each export is scrubbed of API keys and personal information before it is committed.

How the work was run:

1. **Brainstorm.** Read the brief and settle each open decision one at a time: backend language, refusing vs. approximating unsupported briefs, the SMS 160 rule, dedup scope, bonuses, UI layout from browser mockups, and architecture. The result is `docs/superpowers/specs/2026-11-26-smart-campaign-composer-design.md`. A fresh reviewer agent read the design as a builder would, and its open questions went back to me.
2. **Plan.** `docs/superpowers/plans/2026-11-26-smart-campaign-composer.md` has 12 test-first tasks and lists the risks the tests must pin down.
3. **Build.** Each task ran as failing test, then code, then passing test, then commit. A progress ledger recorded every deviation from the plan as a ruling.

Bugs the tests caught during the build, and their fixes, are listed in DECISIONS.md under "Bugs found by tests".

## Exports

- [`2026-12-02-insider-one-smart-campaign-composer-case.txt`](2026-12-02-insider-one-smart-campaign-composer-case.txt): the last session (audit, fixes for issues #62–#75, merges, the first live Claude run and the A/B schema fix it found). Its start was compacted, so the earlier sessions are summarized there rather than exported in full. Local paths, the author email and a second account name are replaced with placeholders.
