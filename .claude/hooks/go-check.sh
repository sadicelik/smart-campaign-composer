#!/bin/sh
# PostToolUse hook: after Claude edits a Go file, report gofmt and go vet problems back to it.
f=$(python3 -c 'import json,sys; print(json.load(sys.stdin).get("tool_input",{}).get("file_path",""))')
case "$f" in *.go) ;; *) exit 0 ;; esac
cd "$CLAUDE_PROJECT_DIR" || exit 0
out=$(gofmt -l "$f"; go vet ./... 2>&1)
[ -z "$out" ] && exit 0
echo "$out" >&2
exit 2 # exit 2 shows stderr to Claude so it fixes the problem
