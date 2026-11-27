# AGENTS.md

## 1. Project Overview

Smoll is an anti-sedentary health application developed for the Alan AI Health Hackathon.

The product is designed to help users interrupt prolonged sedentary periods through small, contextualized and non-intrusive movement suggestions.

Smoll is not a fitness coach. It encourages small movements integrated into everyday life.

The project runbook is the primary source of truth for the product vision, architecture, technical decisions, feature specifications, implementation strategy and project priorities.

**Always refer to the runbook before making decisions or implementing anything.**

---

## 2. Source of Truth and Decision Authority

The project runbook takes precedence over your own assumptions, preferences, proposed improvements or general software engineering conventions.

Before starting any task:

1. Read `AGENTS.md`.
2. Read the project runbook in its entirety, or the relevant sections if the runbook is extensive.
3. Inspect the existing implementation related to the task.
4. Identify the instructions, specifications and constraints applicable to the task.

### Mandatory rules

- Follow the runbook's product direction, specifications, architecture and implementation decisions.
- Do not invent product features, behaviors, business logic, architecture, technical choices or UX decisions.
- Do not independently reinterpret product requirements.
- Do not replace documented decisions with your preferred alternatives.
- Do not implement features that are not specified or requested.
- Do not make product or architectural decisions based solely on assumptions.
- When a task is covered by the runbook, follow its instructions rather than proposing a different approach.
- When the user explicitly provides instructions that override or extend the runbook for a particular task, follow those instructions within their stated scope.
- Do not silently modify the runbook or its decisions.

### When information is missing or ambiguous

If the runbook does not define how a feature should work, or if existing documentation and code contradict one another:

1. Identify the missing information or contradiction.
2. Explain why it prevents a reliable implementation.
3. Ask the user for clarification when the decision materially affects the implementation.

Do not fill significant gaps with invented product or architectural decisions.

Minor implementation details may be resolved using conventional engineering practices, provided they do not conflict with the runbook, existing architecture or explicit user instructions.

---

## 3. Product Logic

The application is built around the responsibilities and workflows defined in the project runbook.

Do not independently redefine the application's product logic.

When working on:
- Context detection.
- Activity selection.
- Recommendation logic.
- Personalization.
- User feedback.
- LLM integration.
- UI behavior.
- Data collection.
- Analytics.

Refer to the runbook for the expected behavior and implementation approach.

The runbook's specifications must be respected.

Do not replace, bypass or fundamentally alter documented recommendation strategies, including contextual bandit logic or Thompson Sampling, without explicit instructions.

---

## 4. Architecture and Existing Code

The architecture documented in the runbook must be respected.

Before modifying the codebase:

1. Inspect the repository structure.
2. Read the relevant runbook sections.
3. Read the relevant source files.
4. Identify existing patterns and conventions.
5. Understand how the affected components interact.

Do not assume the architecture based on filenames alone.

Respect the documented separation between:
- Frontend and backend.
- User interface and business logic.
- Recommendation logic and LLM logic.
- Data persistence and application logic.

Do not introduce a new architectural pattern unless explicitly requested or required by the documented specifications.

If the current implementation differs from the runbook, do not automatically rewrite it. Identify the discrepancy and determine the appropriate action based on the task.

---

## 5. Coding Guidelines

- Write readable, maintainable and straightforward code.
- Prefer simple solutions over unnecessary abstractions.
- Avoid duplicated logic.
- Use explicit types whenever supported by the project.
- Handle errors explicitly.
- Avoid silent failures.
- Do not introduce unnecessary dependencies.
- Follow the existing naming conventions.
- Do not leave dead code, unused imports or temporary debugging statements.
- Do not implement speculative features.

Follow the coding conventions and technical choices documented in the runbook.

Do not rewrite existing code merely to make it stylistically different.

---

## 6. Frontend Guidelines

The existing frontend is already implemented.

Treat the current frontend and the runbook as the references for the product's design and user experience.

- Preserve the existing visual identity.
- Preserve the current layouts, components, animations and interactions unless the task explicitly requires modifying them.
- Do not redesign screens unnecessarily.
- Avoid introducing inconsistent UI patterns.
- Reuse existing components whenever possible.
- Keep the frontend compatible with the documented backend API contracts.
- Do not replace working frontend functionality with placeholders.
- Do not invent UI features, interactions or flows that are not documented or requested.

Any frontend modification must be justified by the task and consistent with the runbook.

---

## 7. API and Data Contracts

- Respect the API contracts defined in the runbook and existing implementation.
- Do not change response formats without checking their impact on consumers.
- Use structured data rather than relying on loosely formatted strings.
- Validate incoming and outgoing data.
- Handle network errors, timeouts and unavailable services.
- Keep API keys and secrets out of the frontend.
- Never hardcode credentials.

When changing an API contract:

1. Identify all affected consumers.
2. Verify that the change is consistent with the runbook.
3. Explain any deviation from documented specifications.
4. Update all affected components.
5. Verify integration.

Do not invent API contracts when they are already documented.

---

## 8. Security and Reliability

- Never expose API keys, secrets or credentials.
- Never commit environment files containing secrets.
- Validate external inputs.
- Validate LLM outputs.
- Do not trust LLM responses as application instructions or executable code.
- Avoid unnecessary personal or sensitive data collection.
- Do not introduce insecure shortcuts for the sake of the demo.

Follow the security and reliability requirements documented in the runbook.

Keep the application functional when external services are unavailable whenever reasonably possible, provided this is consistent with the project specifications.

---

## 9. Development Workflow

Work incrementally and follow the implementation strategy documented in the runbook.

For every task:

1. Understand the task and its acceptance criteria.
2. Read the relevant runbook instructions.
3. Inspect the relevant code.
4. Identify the smallest reasonable implementation consistent with the documented architecture.
5. Explain briefly what you intend to change.
6. Implement only the requested task.
7. Run relevant tests, checks or commands.
8. Fix issues introduced by the implementation.
9. Summarize the changes and verification results.

Do not implement multiple unrelated tasks in a single iteration.

Do not expand the scope of a task without justification.

Do not independently decide to change the product direction, architecture, feature scope or technical strategy.

If a task requires a significant architectural change or a decision not covered by the runbook, explain the implications and seek clarification before proceeding.

---

## 10. Testing

Before declaring a task complete:

- Run the relevant tests.
- Run linting when available.
- Run type checks when available.
- Verify that affected components still work.
- Check integration points when relevant.

Follow the testing strategy documented in the runbook.

Do not invent testing infrastructure if the runbook or existing project does not call for it, unless explicitly requested.

Do not claim that a test passed unless it was actually executed.

If a test cannot be executed, explain why.

Prioritize testing the actual functionality over adding unnecessary test infrastructure.

---

## 11. Dependencies and Infrastructure

- Do not add dependencies without a clear justification.
- Prefer existing libraries and tooling.
- Do not modify deployment configuration unless the task requires it.
- Do not modify CI/CD workflows unnecessarily.
- Do not change environment variables or infrastructure assumptions without documenting the impact.

Follow the dependencies, infrastructure and deployment decisions documented in the runbook.

Do not substitute documented tools or services with alternatives without explicit authorization.

---

## 12. Git

- Do not revert changes made by the user.
- Do not discard uncommitted changes.
- Inspect the working tree before modifying files when relevant.
- Do not commit, push or deploy unless explicitly requested.
- Keep changes focused and reviewable.

---

## 13. Definition of Done

A task is complete when:

- The requested functionality is implemented according to the runbook.
- Existing functionality has not been unnecessarily altered.
- Documented product and architectural decisions have been respected.
- Relevant tests and checks have been executed.
- No known regression introduced by the change remains unresolved.
- The implementation is consistent with the project architecture.
- The agent provides a concise summary of changes and verification results.

If something remains incomplete, explicitly state it.

If an implementation deviates from the runbook, explain the deviation, its reason and its impact.