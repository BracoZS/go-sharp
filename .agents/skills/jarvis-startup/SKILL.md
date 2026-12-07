---
name: jarvis-startup
description: Bootstraps the project-context memory for a new or existing project so any AI agent can resume work without repeated briefings or re-reading everything. After an optional short interview (or none, on request) it creates AGENTS.md, a short index, and .agents/ with PROJECT, STACK, ROADMAP, STATUS, DECISIONS, LOG and specs, so the agent knows the stack, the plan, the current focus, what not to touch yet and which skills to use. Use it whenever the user types /jarvis-startup, says "start a new project", "bootstrap project context", "set up the project structure", or complains about re-explaining context, losing the thread between sessions or burning tokens re-reading files, even if they never name the skill. It does not write application code or install dependencies.
---

# Jarvis Startup

Creates the external memory of a project so any agent can resume work without the user repeating context and without re-reading everything. One principle drives the design: **each file has a single role; what is always read stays short and never grows, and what grows is almost never read.**

## Output

```
AGENTS.md                 index + rules (≤ 80 lines, always loaded)
.agents/
├── PROJECT.md            what it is, type, out of scope, constraints
├── STACK.md              stack, commands, conventions
├── ROADMAP.md            goal, current focus, what comes next
├── STATUS.md             where we left off (overwritten, ≤ 40 lines)
├── DECISIONS.md          decisions and their why (append-only)
├── LOG.md                per-session record (prepend-only, newest first)
└── specs/_TEMPLATE.md    template for per-feature specs
```

The templates live in `assets/templates/`, next to this file. They contain `{{PLACEHOLDERS}}` and `<!-- comments -->` with instructions: replace the former and delete the latter when filling them in.

## Step 0: Survey the ground

1. Look for `AGENTS.md` and `.agents/` in the project root (the current working directory; if the root is not obvious, ask).
2. If they already exist, never overwrite anything without asking. List what exists and what is missing, and ask whether to complete only the missing files (merging the index/rules into an existing `AGENTS.md` without duplicating overlapping rules; ≤ 80 added lines) or overwrite/reset specific files.
3. If the directory already has code (`package.json`, `pyproject.toml`, `go.mod`, `Cargo.toml`, etc.), it is an existing project: read only those manifests, the README, and the top-level folder list (depth 1) to infer the stack, commands, repository structure and project type, and ask the user to confirm them in one line instead of asking questions 2 and 3. Do not explore the source code; it spends tokens for little gain.

## Step 1: Interview

The interview only fills in what cannot be inferred, and every question can be skipped. A skipped or unanswered question means `TBD`, never a guess. Run it in the language the user writes in.

If the user only wants the structure ("just install", "no questions", "skip interview"), skip the interview, use the directory name as the project name and generate everything with `TBD`.

**Default to interactive multiple-choice UI when available.** If your tool supports multiple-choice questions (e.g., `ask_question`), use it as the default first option for all choice questions (Step 0's merge/overwrite question if applicable, plus whichever of questions 2–4 apply) in a single call rather than sending them as plain text. Add an "Other" choice only if the tool does not add one automatically; allow several selections in question 2 and only one in questions 3 and 4. A single call matters because a dismissed call cannot be resumed. After the choices are submitted, ask the remaining open questions (1 and 5, plus stack confirmation if existing project) in plain text. If no multiple-choice tool is available, or the user dismisses the call, fall back to lettered plain text (if still unanswered, use `TBD`).

1. **Name and what it is** (open). "Project name and one line on what it is." Business details such as audience or problem are optional: they do not change how code gets written. If the user volunteers them, fold them into the same line.
2. **Project type** (choice, several allowed). Web app, API, CLI, Library, Desktop app, Mobile app, Data / ML, Other.
3. **Stack** (choice). Already decided, Propose one for me, Not yet.
4. **How progress looks** (choice).
   - a) I have defined phases or milestones.
   - b) There is a final goal and I go step by step.
   - c) It is continuous, with no final goal.
   - d) I don't know yet.
5. **Notes** (open, optional). Suggested text: "Anything you want the agent to know: language for docs and comments, how much it should ask versus decide, deadlines or hosting, code conventions, things not to touch, log time format (24h/12h), the stack if it is already decided…"

Handling the answers:

- **Stack, "Already decided".** If the stack is not named in the notes, ask which in plain text.
- **Stack, "Propose one for me".** Propose it with a one-line justification per choice and wait for confirmation before writing anything. Record what is confirmed in `DECISIONS.md`.
- **Stack, "Not yet".** Leave the stack as `TBD`; do not propose one.
- **Notes.** Route each item to where it belongs:
  - Working preferences (autonomy, style) → a line under "Working rules" in `AGENTS.md`.
  - Deadline, budget, hosting, team → "Constraints" in `PROJECT.md`.
  - Code and git conventions → "Conventions" in `STACK.md`.
  - Things not to touch → "Do not touch yet" in `STATUS.md`.
  - Anything else → one line in `AGENTS.md`.
- **Language.** Default to the language the user writes in, unless the notes say otherwise.

## Step 2: Detect available skills

So the agent knows which skill to use for each task:

1. Check your loaded skills list and look for folders containing a `SKILL.md` in the project's `.agents/skills/`, in `~/.agents/skills/` and in your tool's own skill paths if accessible.
2. Read only each skill's frontmatter (`name`, `description`); the body is not needed.
3. Drop `jarvis-startup` and any skill unrelated to the project's stack, type or kind of work; keep installed sibling `jarvis-*` companion skills (e.g., `jarvis-notes`) since they apply to any Jarvis-bootstrapped project.
4. Build a `Task | Skill` table of at most 8 rows for the Skills section of `AGENTS.md`.

If you find none, write in that section: `None registered. Add "task → skill" here when some are installed.`

## Step 3: Generate the files

Copy each template to its destination, fill it in and clean up the comments. Per-file rules:

| File | How to fill it |
|---|---|
| `AGENTS.md` | At most 80 lines (or at most 80 added lines if merged into an existing `AGENTS.md`). Index and rules only; do not copy content from other files. Do not include the current focus: it lives in `STATUS.md` and `ROADMAP.md`, and duplicating it lets it drift out of sync. Add one line per extra working preference from the notes. |
| `.agents/PROJECT.md` | In the user's own words. "Out of scope" and "Constraints" stay `TBD` until the user provides something; "Out of scope" grows over time. |
| `.agents/STACK.md` | Real versions and commands if manifests exist; otherwise `TBD`. Add the extra rows that fit the project type (table below) and delete command rows that do not apply. |
| `.agents/ROADMAP.md` | See "Filling the roadmap" below. |
| `.agents/STATUS.md` | Current focus copied from `ROADMAP.md`. Done: context structure created. Next: review `PROJECT.md` and `ROADMAP.md`. "Do not touch yet": what sits under Next and Later in the roadmap, what is out of scope, and anything the user said not to touch. |
| `.agents/DECISIONS.md` | One entry (`D-001`, `D-002`…) per stack, architecture or process decision made in the interview. If there were none, keep only the header. |
| `.agents/LOG.md` | A single entry: project start, with date and time (`YYYY-MM-DD (HH:MM)`, 24h by default). |
| `.agents/specs/_TEMPLATE.md` | Source: `assets/templates/spec.md`. Copy it as is, placeholders and comments included. Do not create feature specs: each is written right before that feature is implemented. |

Extra `STACK.md` rows by project type (add only those that apply; unknown values stay `TBD`):

| Type | Rows to consider |
|---|---|
| Web app | framework, styling, browser support, hosting |
| API | protocol (REST, GraphQL, gRPC), auth, docs format, hosting |
| CLI | runtime, supported OS, distribution channel |
| Library | public API surface, supported runtime versions, package registry, versioning policy |
| Desktop app | target OS, packaging, auto-update |
| Mobile app | target platforms, minimum OS versions, distribution |
| Data / ML | data sources, pipeline or notebook tooling, experiment tracking |

### Filling the roadmap

The roadmap has the same structure for every project: Final goal, Current focus, Next, Later. The answer to question 4 decides how it is filled:

- **a) Defined phases.** Put each phase in Next as one line with its objective and a verifiable "done" criterion. The first one becomes Current focus. If the user chose this but gave no phases, propose 2 to 5 and wait for confirmation before writing.
- **b) Final goal, step by step.** Fill Final goal. List in Next only the 1 to 3 steps the user already knows.
- **c) Continuous.** Final goal: `None, continuous project`. Ideas go under Later.
- **d) Don't know yet.** Final goal and Next stay `TBD`.

Current focus is what the user said. If they said nothing and the project starts from scratch, use "Project setup", done when the skeleton builds and runs, and keep any phases under Next. If it is an existing project, use `TBD`.

### General rules

- If something is unknown, write `TBD`. Inventing a fact is worse than leaving it open, because a future agent will treat it as true.
- Short sentences and brief lists; these files will be re-read many times and every line costs tokens.
- Write the generated files in the language chosen in Step 1. The templates are in English, so translate headings and fixed text when generating in another language.
- For dates use `YYYY-MM-DD` (and `YYYY-MM-DD (HH:MM)` in `LOG.md`, 24h local time by default unless the user requests 12h) from your system context or an OS-appropriate shell command; otherwise ask.

## Step 4: Verify

Before replying, check and fix:

- `AGENTS.md` ≤ 80 lines (or ≤ 80 added lines if merged into an existing `AGENTS.md`) and `STATUS.md` ≤ 40 lines (verify line counts).
- No `{{` or `<!--` remains in any generated file, except in `.agents/specs/_TEMPLATE.md`, which keeps them on purpose.
- Every path mentioned in `AGENTS.md` exists.

## Step 5: Hand over

Reply briefly with:

1. The tree of created paths (paths only, not contents).
2. The list of remaining `TBD` items.
3. The next step: the user reviews `PROJECT.md` and `ROADMAP.md` before coding.
4. A ready-made prompt for the first work session (in the chosen language), e.g.: `Read .agents/STATUS.md and let's continue with the current focus.`
5. A reminder to commit `AGENTS.md` and `.agents/` to the repository.

## Limits

- Do not write application code, install dependencies, initialize git, create specs or start implementing. If the user asks for any of that afterwards, it is a separate task.
- `AGENTS.md` is the filename most agents read. If the user's tool requires another one (`CLAUDE.md`, `GEMINI.md`), do not duplicate content: create a one-line file saying `Read AGENTS.md`, or a symlink, and only if asked.
- This skill is used only at kickoff. Day-to-day upkeep (reading `STATUS.md` at the start, closing the session at the end) is defined inside the generated `AGENTS.md`, so the project works even without this skill installed.
