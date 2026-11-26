<!-- Title: Conventional Commits, e.g. "feat(send): retry 429s with Retry-After". Keep the PR to one concern. -->

## Why

<!-- The problem this solves. Link the issue or the part of the brief: Closes #N -->

## What changed

<!-- Grouped by area (audience, content, llm, send, api, web, docs). -->

## How to review

<!-- Where to start and which files carry the logic; what can be skimmed. -->

## How it was tested

<!-- Commands run and what they showed. New behaviour needs a test that failed first. -->

- [ ] `make test` passes
- [ ] Send-path changes have an integration test in `internal/send/send_integration_test.go`

## Risks and not done

<!-- Known gaps, deferred work, anything a reviewer should double-check. -->

## Checklist

- [ ] LLM output still never reaches SQL; new rule fields go through the whitelist
- [ ] `README.md`, `DECISIONS.md` and `CLAUDE.md` match the code
- [ ] No secrets or personal data (`.env`, keys, emails) in the diff
