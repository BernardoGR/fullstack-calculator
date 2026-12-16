#!/usr/bin/env bash
# Review markers for the pre-push gate (push-gate.sh).
#
#   review-marker.sh tree          Print the git tree hash of the current working
#                                  tree: tracked and untracked files, honouring
#                                  .gitignore, including uncommitted changes.
#   review-marker.sh mark <tree>   Record <tree> as reviewed, but only if the
#                                  working tree still has exactly that tree.
#
# The code-reviewer subagent runs `tree` when it starts and `mark` when it ends
# with no blocking findings. Keying on a tree (not a commit or a diff) lets a
# review run before the last commit exists: committing exactly the reviewed
# content yields the same HEAD^{tree}, which push-gate.sh looks up. Any change
# after the review, including one made while the review was running, produces a
# different tree and needs a new review.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
git_dir="$(git rev-parse --git-dir)"
marker_dir="$(git rev-parse --git-common-dir)/claude-review"

current_tree() {
  local tmp_index
  tmp_index="$(mktemp)"
  # Start from the real index (makes `add -A` fast); git rejects an empty file
  # as an index, so remove the temp file when there is no index yet.
  if [[ -f "$git_dir/index" ]]; then cp "$git_dir/index" "$tmp_index"; else rm -f "$tmp_index"; fi
  GIT_INDEX_FILE="$tmp_index" git add -A
  GIT_INDEX_FILE="$tmp_index" git write-tree
  rm -f "$tmp_index"
}

case "${1:-}" in
  tree)
    current_tree
    ;;
  mark)
    want="${2:?usage: review-marker.sh mark <tree>}"
    have="$(current_tree)"
    if [[ "$have" != "$want" ]]; then
      echo "Not marked: the working tree changed during the review (reviewed ${want:0:12}, now ${have:0:12}). Review again." >&2
      exit 1
    fi
    mkdir -p "$marker_dir"
    touch "$marker_dir/$want"
    echo "Marked reviewed tree $want"
    ;;
  *)
    echo "usage: review-marker.sh tree | mark <tree>" >&2
    exit 64
    ;;
esac
