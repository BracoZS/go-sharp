# Stack and conventions

## Stack

| Layer | Technology | Version | Note |
|---|---|---|---|
| {{LAYER}} | {{TECHNOLOGY}} | {{VERSION}} | {{NOTE}} |
<!-- One row per layer, plus rows that fit the project type. TBD if the stack is undecided. -->

## Repository structure
<!-- Short functional map of where things live (folder -> role: routes, services, data, state), one line each. TBD if it does not exist yet. -->
{{STRUCTURE}}

## Commands

| Action | Command |
|---|---|
| Install | {{CMD_INSTALL}} |
| Develop | {{CMD_DEV}} |
| Test | {{CMD_TEST}} |
| Lint | {{CMD_LINT}} |
| Build | {{CMD_BUILD}} |
| Verify | {{CMD_VERIFY}} |
<!-- Commands to develop, build, and verify nothing broke (e.g. typecheck, test, build). Delete rows that do not apply. -->

## Conventions
<!-- Record patterns a linter cannot enforce; skip formatting rules handled by linters. -->
- Code: {{CODE_CONVENTIONS}}
- Errors: {{ERROR_HANDLING}}
<!-- Error-handling pattern (e.g. typed client errors, server logging, controlled results). TBD if undecided. -->
- Git: {{GIT_CONVENTIONS}}
- Tests: {{TEST_CONVENTIONS}}

## Avoid
- {{AVOID}}
