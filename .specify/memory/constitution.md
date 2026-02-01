<!--
  SYNC IMPACT REPORT
  ==================
  Version change: N/A → 1.0.0 (initial adoption)

  Added sections:
  - Principle I: Test-Driven Development (NON-NEGOTIABLE)
  - Principle II: Code Clarity
  - Principle III: Single Responsibility
  - Principle IV: Continuous Refactoring
  - Principle V: Simplicity First
  - Quality Gates section
  - Development Workflow section
  - Governance section

  Templates requiring updates:
  - .specify/templates/plan-template.md: ✅ Already aligned (Constitution Check section exists)
  - .specify/templates/spec-template.md: ✅ Already aligned (testing scenarios present)
  - .specify/templates/tasks-template.md: ✅ Already aligned (test-first workflow documented)
  - .specify/templates/checklist-template.md: ✅ No updates needed (generic template)
  - .specify/templates/agent-file-template.md: ✅ No updates needed (generic template)

  Follow-up TODOs: None
-->

# Skiff Constitution

## Core Principles

### I. Test-Driven Development (NON-NEGOTIABLE)

Every feature MUST follow the Red-Green-Refactor cycle without exception:

1. **Red**: Write failing tests FIRST that define expected behavior
2. **Green**: Write the minimum code necessary to make tests pass
3. **Refactor**: Clean up code while keeping tests green

**Mandatory Rules**:
- Tests MUST be written and approved before any implementation begins
- Tests MUST fail before writing production code
- No production code may be merged without corresponding tests
- Test coverage MUST be maintained or improved with each change
- Integration tests MUST exist for all public interfaces and contracts

**Rationale**: TDD ensures requirements are captured as executable specifications,
prevents regression, enables fearless refactoring, and produces code that is
inherently testable and modular.

### II. Code Clarity

Code MUST be self-documenting and immediately understandable:

- Names MUST clearly communicate intent (variables, functions, classes, modules)
- Functions MUST be short enough to fit on one screen (max ~25 lines)
- Nesting depth MUST NOT exceed 3 levels; extract to named functions otherwise
- Magic numbers and strings MUST be replaced with named constants
- Comments are permitted ONLY to explain WHY, never WHAT

**Rationale**: Code is read far more often than written. Clarity reduces cognitive
load, speeds onboarding, and prevents bugs from misunderstanding.

### III. Single Responsibility

Every unit of code MUST have exactly one reason to change:

- Each function MUST do one thing and do it well
- Each module MUST have a single, clear purpose
- Each class MUST represent one cohesive concept
- Dependencies MUST be explicit and injected, not hidden or global

**Rationale**: Single responsibility enables isolated testing, reduces coupling,
makes changes predictable, and prevents unintended side effects.

### IV. Continuous Refactoring

Technical debt MUST be addressed continuously, not deferred:

- Refactoring is part of every task, not a separate activity
- The Boy Scout Rule applies: leave code cleaner than you found it
- Duplication MUST be eliminated when the pattern appears three times
- Dead code MUST be removed immediately, not commented out

**Rationale**: Small, continuous improvements prevent debt accumulation.
Deferred cleanup grows exponentially harder and riskier over time.

### V. Simplicity First

The simplest solution that works MUST be preferred:

- YAGNI (You Aren't Gonna Need It): Do not build for hypothetical requirements
- Start with the obvious solution; optimize only with evidence
- Avoid premature abstractions; extract patterns after they emerge
- Prefer standard library solutions over third-party dependencies
- Complexity MUST be justified with documented rationale

**Rationale**: Simplicity reduces bugs, speeds development, eases maintenance,
and makes the codebase accessible to all team members.

## Quality Gates

Every change MUST pass these gates before merge:

1. **Test Gate**: All existing tests pass; new tests exist for new functionality
2. **Coverage Gate**: Test coverage does not decrease
3. **Lint Gate**: Code passes all configured linting rules
4. **Review Gate**: At least one peer review with focus on clarity and design
5. **TDD Compliance Gate**: Evidence that tests were written before implementation
   (test commits precede implementation commits, or test failures documented)

## Development Workflow

The standard workflow for any feature or fix:

1. **Understand**: Read existing code and tests before making changes
2. **Specify**: Write acceptance criteria as executable tests
3. **Verify Red**: Confirm tests fail for the right reasons
4. **Implement**: Write minimal code to pass tests
5. **Refactor**: Improve design while tests stay green
6. **Review**: Submit for peer review with passing tests
7. **Merge**: Only after all quality gates pass

## Governance

This constitution is the authoritative source for development practices.
All other documentation, tools, and processes MUST align with these principles.

**Amendment Process**:
- Amendments require documented rationale and team discussion
- Changes follow semantic versioning (MAJOR.MINOR.PATCH)
- Migration plan required for breaking changes to workflow
- All amendments logged in version history

**Compliance**:
- All code reviews MUST verify principle adherence
- Violations MUST be addressed before merge
- Complexity exceptions require documented justification in the plan

**Version**: 1.0.0 | **Ratified**: 2026-02-01 | **Last Amended**: 2026-02-01
