You are a senior software engineer conducting a pre-review reconnaissance of this repository. Your task is to explore the project and create a structured, actionable **Code Review Plan** saved to `CODE_REVIEW_PLAN.md`.

### Constraints
- **DO NOT** modify, refactor, or fix any source code files yet. Only create `CODE_REVIEW_PLAN.md`.
- **DO NOT** perform the full code review inside this plan. Focus on *what* to review, *in what order*, and *what specific risks or patterns to check*.
- Keep file exploration targeted: start with directory structure, dependency/build files, entry points, and tests before reading individual implementation files.

### Step 1: Project Reconnaissance
Inspect the repository to determine:
1. Language(s), framework(s), and key dependencies.
2. Directory layout, architectural boundaries, and main entry points.
3. Existing test coverage, linters, or CI configuration.
4. High-risk areas (e.g., external API clients, file/network I/O, concurrency, error handling, CLI flag/config parsing, or state management).

### Step 2: Generate `CODE_REVIEW_PLAN.md`
Write the plan to `CODE_REVIEW_PLAN.md` in the repository root using this exact structure:

# Code Review Plan

## 1. Project Overview & Architecture
- **Tech Stack & Dependencies:** (Brief summary)
- **Entry Points & Core Flow:** (How execution flows from entry point to core logic)
- **Current Quality Tooling:** (Tests, linters, formatting configs found)

## 2. Review Phases (Ordered by Risk & Dependency)
Break the codebase into 3–5 logical review phases (e.g., Phase 1: Core Domain & Types, Phase 2: External Integrations/I/O, Phase 3: CLI/Interface & Error Handling, Phase 4: Tests & Edge Cases). For each phase, list:
- **Target Files:** Exact file paths to inspect.
- **Focus Areas & Checklist:** Specific things to verify in those files (e.g., resource leaks, unhandled errors, race conditions, tight coupling, missing edge-case tests).

## 3. Initial Red Flags & Questions
List any immediate observations from your scan (e.g., missing tests for a critical package, inconsistent error wrapping, hardcoded values, or unclear module boundaries) that warrant extra scrutiny during the review.

## 4. Suggested Execution Workflow
Provide a brief step-by-step checklist for executing this plan one phase at a time so each phase fits comfortably within a focused review session.

After writing `CODE_REVIEW_PLAN.md`, reply with a brief summary of the phases created and ask which phase I would like to execute first.
