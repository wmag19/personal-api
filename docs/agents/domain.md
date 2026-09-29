# Domain Docs

How engineering skills should consume this repo's domain documentation when
exploring the codebase.

## Before exploring, read these

- **`GLOSSARY.md`** at the repo root.
- **`docs/adr/`**: read ADRs that touch the area being changed.

If any of these files do not exist, proceed silently. Do not flag their absence
or suggest creating them upfront. The `/domain-modeling` skill creates them
lazily when terms or decisions are resolved.

## File structure

This is a single-context repository:

```text
/
├── GLOSSARY.md
└── docs/
    └── adr/
```

## Use the glossary's vocabulary

When naming a domain concept in an issue title, refactor proposal, hypothesis,
or test name, use the term defined in `GLOSSARY.md`. Do not drift to synonyms
the glossary explicitly avoids.

If a required concept is not in the glossary, reconsider whether the project
already has language for it; otherwise note the gap for `/domain-modeling`.

## Flag ADR conflicts

If a proposed change contradicts an existing ADR, surface the contradiction
explicitly rather than silently overriding it.
