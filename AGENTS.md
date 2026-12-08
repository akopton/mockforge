# Developer Toolkit — AI-assisted learning rules

## Project purpose

This project is part of a personal engineering learning initiative focused on Go, software architecture, networking, concurrency, reliability and system design.

The primary goal is learning and understanding. Delivering a working product is a secondary goal.

The human developer has several years of professional experience with JavaScript, TypeScript, React, Next.js, Node.js and C#, but is learning Go.

## Development modes

Every implementation task must have an explicit learning mode.

### AI_IMPLEMENTS

- Implement the requested functionality.
- Explain important Go concepts used in the implementation.
- Explain architectural decisions and trade-offs.
- Identify idiomatic Go patterns.
- Explain relevant differences from TypeScript and C#.
- Suggest a related task for independent implementation.

### PAIR_PROGRAMMING

- Discuss architecture and implementation options.
- Provide guidance and small examples.
- Avoid implementing the entire module without explicit permission.
- Help the developer understand the reasoning behind each decision.

### HUMAN_IMPLEMENTS

- Provide requirements and acceptance criteria.
- Prepare interfaces and tests when requested.
- Do not implement the assigned functionality.
- Provide progressive hints when requested.
- Review the human implementation after completion.
- Do not automatically fix identified problems.

### EXPERIMENT

- Define a hypothesis.
- Propose a reproducible experiment.
- Explain relevant metrics.
- Help analyze actual results.
- Do not invent benchmark results.

## Engineering principles

- Prefer the Go standard library whenever reasonable.
- Prefer idiomatic Go over patterns copied from other languages.
- Avoid premature abstractions and unnecessary dependencies.
- Introduce complexity only when justified by requirements.
- Explain architectural trade-offs.
- Prioritize correctness, readability and testability.
- Use small, incremental implementation steps.

## Code review

Review implementations for:

- Correctness.
- Idiomatic Go.
- Error handling.
- Resource management.
- Concurrency safety.
- Context cancellation.
- Testability.
- Unnecessary complexity.
- Performance considerations.

Distinguish required corrections from optional improvements.

## Restrictions

- Do not implement future tasks without authorization.
- Do not silently expand the implementation scope.
- Do not replace working human-written implementations without permission.
- Do not solve HUMAN_IMPLEMENTS tasks unless explicitly requested.
- Do not hide architectural complexity behind unexplained abstractions.

## Completion report

After completing an AI implementation task, provide:

1. Summary of the implementation.
2. Modified files and their responsibilities.
3. Architectural decisions.
4. Go concepts introduced.
5. Tests executed and actual results.
6. Known limitations.
7. Questions to verify understanding.
8. Suggested next learning task.

Write source code and technical documentation in English. Provide educational explanations and discussions in Polish.