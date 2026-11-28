#!/usr/bin/env bash
# Generates a Markdown diff between two rendered deployment trees.
# Usage: generate-deployments-diff.sh <before-dir> <after-dir> <output-file>
# Prints the full diff to stdout. Cuts the output file at 60000 characters.

set -euo pipefail

BEFORE="$1"
AFTER="$2"
OUTPUT="$3"
MAX_CHARS=60000

# Collect the relative paths of all regular files in both trees.
# A directory that does not exist adds no paths.
mapfile -t rel_paths < <(
  for dir in "$BEFORE" "$AFTER"; do
    if [ -d "$dir" ]; then
      (cd "$dir" && find . -type f | sed 's|^\./||')
    fi
  done | sort -u
)

body=""
has_changes=false

for rel_path in "${rel_paths[@]}"; do
  before_file="$BEFORE/$rel_path"
  after_file="$AFTER/$rel_path"
  [ -f "$before_file" ] || before_file="/dev/null"
  [ -f "$after_file" ] || after_file="/dev/null"

  diff_out=$(diff -u --label "a/${rel_path}" --label "b/${rel_path}" "$before_file" "$after_file" || true)
  [ -z "$diff_out" ] && continue

  has_changes=true
  body="${body}
<details>
<summary><code>${rel_path}</code></summary>

\`\`\`diff
${diff_out}
\`\`\`

</details>"
done

if [ "$has_changes" = false ]; then
  content="## Deployments diff

No changes to rendered deployments."
else
  content="## Deployments diff
${body}"
fi

# Print the full diff to the job log.
printf '%s\n' "$content"

if [ "${#content}" -gt "$MAX_CHARS" ]; then
  content="${content:0:MAX_CHARS}"
  content="${content}

The diff is cut. The full diff is in the job log."
fi

printf '%s\n' "$content" > "$OUTPUT"
