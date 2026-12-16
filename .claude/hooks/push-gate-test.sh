#!/usr/bin/env bash
# Tests for push-gate.sh and review-marker.sh, run in throwaway repositories
# (a temp dir with a bare "origin"). Usage: bash .claude/hooks/push-gate-test.sh
# Exits non-zero if any case fails.
set -u
H="$(cd "$(dirname "$0")" && pwd)"
S="$(mktemp -d)"
trap 'rm -rf "$S"' EXIT
P=push      # keep the literal subcommand out of the command line that runs this file
C=commit
cd "$S"
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t

git init -q --bare origin.git
git init -q -b main repo && cd repo
git remote add origin "$S/origin.git"
mkdir -p docs .claude src && echo base > src/a.go && echo doc > README.md
git add -A && git $C -qm init && git $P -q origin main 2>/dev/null
R="$S/repo"
export CLAUDE_PROJECT_DIR="$R"

pass=0 fail=0
j() { jq -cn --arg c "$1" --arg d "${2:-$R}" '{tool_name:"Bash",tool_input:{command:$c},cwd:$d}'; }
gate() { # gate <want-exit> <description> <command> [cwd]
  j "$3" "${4:-$R}" | bash "$H/push-gate.sh" >/dev/null 2>"$S/err"
  local rc=$?
  if [[ $rc == "$1" ]]; then pass=$((pass+1)); echo "ok   $rc  $2"
  else fail=$((fail+1)); echo "FAIL $rc (want $1)  $2"; sed 's/^/       /' "$S/err"; fi
}

# --- not a push / nothing to push -------------------------------------------
gate 0 "non-git command"                          "ls -la"
gate 0 "git log mentioning the word"              "git log --grep $P"
gate 0 "nothing ahead of origin/main"             "git $P origin main"

# --- unreviewed code change ahead -------------------------------------------
echo change >> src/a.go && git add -A && git $C -qm code
gate 2 "plain push"                               "git $P"
gate 2 "push with remote and branch"              "git $P origin main"
gate 2 "after cd &&"                              "cd $R && git $P"
gate 2 "absolute path to git"                     "/usr/bin/git $P"
gate 2 "git -c option"                            "git -c user.name=x $P"
gate 2 "git --no-pager"                           "git --no-pager $P"
gate 2 "git -C dir"                               "git -C $R $P" "/"
gate 2 "line continuation after git"              $'git \\\n'"$P origin main"
gate 2 "from a subdirectory"                      "git $P" "$R/src"
gate 2 "commit and push in one command"           "git $C -m x && git $P"
gate 2 "add, commit, push in one command"         "git add -A && git $C -m x && git $P"
gate 2 "rebase then push"                         "git pull --rebase && git $P"
gate 0 "dry run"                                  "git $P --dry-run"
gate 0 "dry run short flag"                       "git $P -n origin main"
gate 2 "commit -n is not a dry run"               "git $C -n -m x; git $P"

# --- other repositories are not gated ---------------------------------------
git init -q -b main "$S/other" && (cd "$S/other" && echo x > f && git add f && git $C -qm x)
gate 0 "push from another repo (cwd)"             "git $P" "$S/other"
gate 0 "push via -C to another repo"              "git -C $S/other $P" "$R"

# --- review marker ----------------------------------------------------------
tree="$(bash "$H/review-marker.sh" tree)"
echo "     (reviewed tree ${tree:0:12})"
gate 2 "tree reviewed but not marked yet"         "git $P"
echo edit >> src/a.go
if bash "$H/review-marker.sh" mark "$tree" 2>/dev/null; then fail=$((fail+1)); echo "FAIL mark accepted a changed tree"
else pass=$((pass+1)); echo "ok      mark refuses when the tree changed during review"; fi
git checkout -q -- src/a.go
bash "$H/review-marker.sh" mark "$tree" >/dev/null && echo "     (marked)"
gate 0 "reviewed content"                         "git $P origin main"
gate 0 "reviewed content, from subdirectory"      "git $P" "$R/src"

# Review before the last commit exists: marking the working tree, then
# committing exactly that content, yields the same tree.
echo more >> src/a.go
tree2="$(bash "$H/review-marker.sh" tree)" && bash "$H/review-marker.sh" mark "$tree2" >/dev/null
git add -A && git $C -qm "reviewed before commit"
gate 0 "committed exactly the reviewed content"   "git $P"

echo sneaky >> src/a.go && git add -A && git $C -qm "after review"
gate 2 "content changed after review"             "git $P"

# Untracked junk at review time makes the reviewed tree differ from HEAD^{tree}.
git reset -q --hard HEAD~1 && echo junk > scratch.txt
tree3="$(bash "$H/review-marker.sh" tree)" && bash "$H/review-marker.sh" mark "$tree3" >/dev/null
rm scratch.txt && echo zzz >> src/a.go && git add -A && git $C -qm x2
gate 2 "review included files that were not committed" "git $P"

# --- documentation-only pushes ----------------------------------------------
git reset -q --hard origin/main
echo more >> README.md && echo d > docs/x.md && git add -A && git $C -qm docs
gate 0 "docs-only push"                           "git $P"
echo rule > .claude/agent.md && git add -A && git $C -qm agent
gate 2 "markdown under .claude is not docs-only"  "git $P"

# --- failure handling -------------------------------------------------------
git reset -q --hard origin/main && echo y >> src/a.go && git add -A && git $C -qm y
gate 2 "missing cwd directory fails closed"       "git $P" "$S/does-not-exist"
echo 'not json' | bash "$H/push-gate.sh" >/dev/null 2>&1; rc=$?
[[ $rc == 0 ]] && { pass=$((pass+1)); echo "ok   0  invalid hook input does not block other commands"; } \
               || { fail=$((fail+1)); echo "FAIL $rc invalid hook input"; }

echo "--- $pass passed, $fail failed"
[[ $fail == 0 ]]
