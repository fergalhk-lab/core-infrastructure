# Agent instructions

This repository is a monorepo for core infrastructure. It holds Terraform root modules, Helm chart manifests that a pipeline renders to a deployment repository, Packer images, and Go utilities. The wiki in `docs/agents/` records how the parts connect and why they are as they are. Start at [docs/agents/index.md](docs/agents/index.md).

## Keep the wiki current

1. Before you change the repository, read `docs/agents/index.md`. Then read each page that covers a path you will change.
2. To find the pages that cover a file, search the `sources` entries in `docs/agents/` for the file path and for each parent directory of the file.

   ```bash
   grep -rn --include='*.md' -e '<directory or file path>' docs/agents/
   ```

   Each `sources` entry is a line in the frontmatter of a page. Prose that names the path also matches the search. Ignore those hits.

3. When your change makes a statement on a page false or incomplete, update the page in the same commit.
4. When you add a part that no page covers, add a page or add the path to the `sources` of an existing page. Add new pages to `index.md`.
5. When you delete or move a path, update each `sources` entry and each link that names it.
6. When you learn the intent of a part from the user, record it in the "Intent" section with the date. Name the evidence for each Intent statement: a commit hash, a statement from the user, a design specification, or a code comment in a named file.
7. Do not copy volatile values into a page. Refer to the file.
8. If you find a page that is wrong, correct it, even if your task did not cause the error.

## Workflow rules

- Do not commit or push to `main`. Use a separate branch.
- Do not commit plans, specifications or design documents. `docs/superpowers/` is in `.gitignore`.
- A test must be able to fail because of a defect in code written in this repository. Do not write a test that can fail only when a dependency changes or when a person edits a document.
- Do not test generated files by reading them and asserting their contents. Generate them again and compare.
- Do not test documentation by parsing markdown.
- Do not test third-party libraries or generators.
- If a change has no hand-written logic, write no tests and state which check verifies the change.
- Test behaviour against a real external system as an integration test. Write it when a real consumer exists.

## Conventions

The rules that apply across the repository are in [docs/agents/conventions.md](docs/agents/conventions.md).
