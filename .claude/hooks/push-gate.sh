#!/usr/bin/env bash
# PreToolUse hook (Bash): block a `git push` of this repo whose content the
# code-reviewer subagent has not reviewed. Exit 2 blocks the command, and
# stderr is shown to Claude as the reason.
#
# Allowed without review: anything that is not a push, a dry run, a push from
# another repository, nothing to push, and pushes that only touch
# documentation (docs/ or *.md outside .claude/).
#
# Pushes the user runs from their own terminal (or with `!` in the prompt) do
# not go through this hook: that is the deliberate escape hatch.
#
# Adapted from the revision-previa gate in the author's school-sales-ai repo.
set -uo pipefail

input="$(cat)"
command="$(jq -r '.tool_input.command // ""' <<<"$input" 2>/dev/null)" || exit 0
cwd="$(jq -r '.cwd // ""' <<<"$input" 2>/dev/null)" || cwd=""

# Join backslash-newline continuations so `git \` + newline + `push` is seen.
continuation=$'\\\n'
command="${command//"$continuation"/ }"

# `git` (also /usr/bin/git) plus any global options (-C dir, -c k=v,
# --no-pager, --git-dir=…), then the subcommand.
git_cmd='(^|[^[:alnum:]_-])git([[:space:]]+(-[Cc][[:space:]]+[^[:space:]]+|--[a-z-]+(=[^[:space:]]+)?))*[[:space:]]+'
grep -Eq "${git_cmd}push([[:space:]]|$)" <<<"$command" || exit 0

# From here on this is a push. Unexpected failures block it rather than let
# unreviewed code out; the checks below exit 0 explicitly where a push is fine.
trap 'rc=$?; if [[ $rc -ne 0 && $rc -ne 2 ]]; then echo "Push gate: internal error ($rc); push blocked." >&2; exit 2; fi' EXIT

# The hook runs once, before the WHOLE command: anything that moves HEAD earlier
# in the same command would be pushed without this check seeing it.
if grep -Eq "${git_cmd}(commit|merge|rebase|cherry-pick|revert|am|pull|reset|checkout|switch|stash)([[:space:]]|$)" <<<"$command"; then
  echo "Push blocked: run the commit (or anything else that moves HEAD) and the push as separate commands, so the gate checks what is actually pushed." >&2
  exit 2
fi

# A dry run pushes nothing; only the push's own flags count.
push_args="$(grep -oE 'push([[:space:]][^;&|]*)?' <<<"$command" | head -1)"
grep -Eq -- '(--dry-run|[[:space:]]-n([[:space:]]|$))' <<<"$push_args" && exit 0

# Work in the repository being pushed: the hook's cwd, then any `git -C <dir>`.
cd "${cwd:-${CLAUDE_PROJECT_DIR:-.}}" || exit 2
c_dir="$(grep -oE "git[[:space:]]+-C[[:space:]]+[^[:space:]]+" <<<"$command" | head -1 | awk '{print $3}')"
if [[ -n "$c_dir" ]]; then
  c_dir="${c_dir//\"/}"
  c_dir="${c_dir//\'/}"
  cd "$c_dir" || exit 2
fi

# Only this project's repository is gated.
top="$(git rev-parse --show-toplevel 2>/dev/null)" || exit 0
project_top="$(cd "${CLAUDE_PROJECT_DIR:-.}" && git rev-parse --show-toplevel 2>/dev/null)" || exit 0
[[ "$top" == "$project_top" ]] || exit 0

upstream="origin/main"
git rev-parse --verify --quiet "$upstream" >/dev/null || exit 0

# Nothing of ours to push.
[[ -z "$(git rev-list "$upstream..HEAD")" ]] && exit 0

# Documentation-only pushes need no review. Markdown under .claude/ is not
# documentation: it includes the reviewer's own instructions.
code_files="$(git diff --name-only "$upstream...HEAD" | grep -vE '^docs/|\.md$' || true)"
claude_md="$(git diff --name-only "$upstream...HEAD" | grep -E '^\.claude/.*\.md$' || true)"
[[ -z "$code_files" && -z "$claude_md" ]] && exit 0

tree="$(git rev-parse 'HEAD^{tree}')"
[[ -n "$tree" && -e "$(git rev-parse --git-common-dir)/claude-review/$tree" ]] && exit 0

cat >&2 <<EOF
Push blocked: the content of HEAD ($(git rev-parse --short HEAD), tree ${tree:0:12}) has not been reviewed.
Run the code-reviewer subagent over everything not on $upstream, fix what is blocking (and review
again if anything changed), then retry the push. The user can skip the review by pushing from their
own terminal.
EOF
exit 2
