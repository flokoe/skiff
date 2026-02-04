# Skiff Development Guidelines

## TDD is Non-Negotiable

Every feature follows Red-Green-Refactor:
1. **Red**: Write failing tests FIRST
2. **Green**: Minimum code to pass
3. **Refactor**: Clean up, keep tests green

Tests MUST exist and fail before writing implementation code.

## Code Standards

- **Clarity**: Self-documenting names, functions ≤25 lines, nesting ≤3 levels
- **Single Responsibility**: One function = one thing, explicit dependencies
- **Simplicity**: YAGNI—no hypothetical features, obvious solutions first
- **No Dead Code**: Remove immediately, don't comment out

## Quality Gates (All Required)

1. All tests pass
2. Coverage maintained or improved
3. Linting passes (`golangci-lint run`)
4. TDD compliance (tests precede implementation)

## Workflow

1. Read existing code/tests first
2. Write acceptance tests
3. Verify tests fail
4. Implement minimal solution
5. Refactor while green

