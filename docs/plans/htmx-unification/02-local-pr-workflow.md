# Local PR Workflow

This repository is being initialized as a local Git repository with GitHub
workflow coupling removed. Use local branches and documented PR records.

## Branch Lifecycle

1. Start from a clean `main`.
2. Create the slice branch:

   ```powershell
   git switch -c pr/NNN-short-name
   ```

3. Make only the changes listed for that PR.
4. Run the slice verification gate.
5. Commit with a scoped message:

   ```powershell
   git commit -m "PR-NNN: short summary"
   ```

6. Create or update `docs/plans/htmx-unification/prs/PR-NNN.md`.
7. Review cold from the diff:

   ```powershell
   git diff main...HEAD
   ```

8. Fix required findings on the same branch.
9. Merge only after approval:

   ```powershell
   git switch main
   git merge --no-ff pr/NNN-short-name
   ```

## PR Record Template

```markdown
# PR-NNN: Title

## Scope

## Verification

## Cold Review Findings

## Resolution

## Merge Evidence
```

## Review Rules

- Findings come first.
- Treat self-authored changes as untrusted until reviewed from the diff.
- Do not merge with known required findings open.
- Record skipped verification with a concrete reason.
- Keep unrelated files out of each branch.

## Local Git Rules

- `main` is the only integration branch.
- Do not add GitHub remotes unless explicitly requested later.
- Do not recreate `.github/` workflows during this local phase.
- Use tags only after release planning reaches PR-008 or later.
