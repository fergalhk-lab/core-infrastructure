#!/usr/bin/env bash
# Generates a Markdown diff between two rendered deployment trees.
# Usage: generate-deployments-diff.sh <before-dir> <after-dir> <output-file>
# Prints the full diff to stdout. Keeps the output file within the comment limit
# by adding whole file blocks only.

set -euo pipefail

BEFORE="$1"
AFTER="$2"
OUTPUT="$3"
MAX_BODY=60000   # Blocks stop when the comment would pass this length.
MAX_TOTAL=65000  # The comment, with the list of left-out files, stays within this length.

# Collect the relative paths of all regular files in both trees.
# A directory that does not exist adds no paths.
mapfile -t rel_paths < <(
  for dir in "$BEFORE" "$AFTER"; do
    if [ -d "$dir" ]; then
      (cd "$dir" && find . -type f | sed 's|^\./||')
    fi
  done | sort -u
)

header="## Deployments diff"
changed_paths=()
blocks=()

for rel_path in "${rel_paths[@]}"; do
  before_file="$BEFORE/$rel_path"
  after_file="$AFTER/$rel_path"
  [ -f "$before_file" ] || before_file="/dev/null"
  [ -f "$after_file" ] || after_file="/dev/null"

  diff_out=$(diff -u --label "a/${rel_path}" --label "b/${rel_path}" "$before_file" "$after_file" || true)
  [ -z "$diff_out" ] && continue

  changed_paths+=("$rel_path")
  blocks+=("
<details>
<summary><code>${rel_path}</code></summary>

\`\`\`diff
${diff_out}
\`\`\`

</details>")
done

if [ "${#blocks[@]}" -eq 0 ]; then
  printf '%s\n\nNo changes to rendered deployments.\n' "$header" | tee "$OUTPUT"
  exit 0
fi

# Print the full diff to the job log.
full="$header"
for block in "${blocks[@]}"; do
  full="${full}
${block}"
done
printf '%s\n' "$full"

# Add blocks while they fit. Stop at the first block that does not fit.
content="$header"
included=0
for block in "${blocks[@]}"; do
  candidate="${content}
${block}"
  if [ "${#candidate}" -gt "$MAX_BODY" ]; then
    break
  fi
  content="$candidate"
  included=$((included + 1))
done

left_out=$((${#blocks[@]} - included))
if [ "$left_out" -gt 0 ]; then
  notice="The diff is cut. The full diff is in the job log."
  listing=""
  for path in "${changed_paths[@]:included}"; do
    listing="${listing}
- \`${path}\`"
  done
  with_list="${content}

${notice} These ${left_out} file(s) are left out:
${listing}"
  if [ "${#with_list}" -le "$MAX_TOTAL" ]; then
    content="$with_list"
  else
    content="${content}

${notice} ${left_out} file(s) are left out. The list is too long to show."
  fi
fi

printf '%s\n' "$content" > "$OUTPUT"
