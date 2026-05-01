---

stepsCompleted:

- step-01-init
- step-02-discovery
- step-02b-vision
- step-02c-executive-summary
- step-03-success
- step-04-journeys
- step-05-domain
- step-06-innovation
- step-07-project-type
- step-08-scoping
- step-09-functional
- step-10-nonfunctional
- step-11-polish
- step-12-complete
inputDocuments:
- _bmad-output/project-context.md
workflowType: prd
lastEdited: 2026-05-01
editHistory:
  - date: 2026-05-01
    changes: >
      Phase 3 Web Interface additions (sprint-change-proposal-2026-05-01.md §3A):
      updated Project Classification (project type); added Phase 3 sentence to
      Executive Summary; added Phase 3 bullet to Growth Features; amended NFR-S1
      to carve out todo serve; added NFR-S4 (server locality); added FR32-FR38
      (Web Interface subsection).
briefCount: 0
researchCount: 0
brainstormingCount: 0
projectDocsCount: 0
classification:
projectType: cli_tool
projectTypeNotes: Local-first, single-process; v1 targets a single active user per machine.
domain: personal productivity
complexity: low
complexityNotes: Low regulatory and market complexity; primary non-regulatory risks are data integrity and clear task lifecycle semantics.
projectContext: greenfield
audienceNotes: Solo operators; others fit only where the same local single-user constraints apply—multi-user collaboration is out of scope unless explicitly added later.
elicitation:
applied:
  - first_principles_analysis
  - pre_mortem_analysis
  requirementRefinements:
  - Persist tasks using crash-safe writes (e.g., atomic write-then-rename or equivalent).
  - Provide a recovery posture (last-known-good copy, rotating backup file, or explicit user backup guidance acceptable for v1).
  - Mutating commands return unambiguous success or error feedback (stdout/stderr per project-context).
  - Confirm destructive operations that can wipe or bulk-delete data; document behavior for single-task delete.
  - Document concurrency expectations for v1 (prefer single writer; if multiple processes are possible, define behavior or use locking).
  - Minimum task model includes stable identity, human-readable text, and explicit lifecycle state (exact states named in vision/spec).

---

# Product Requirements Document - simple-demo-app-for-bmad

**Author:** prabath
**Date:** 2026-04-19
**Revised:** 2026-04-21 — Brought into alignment with the **implemented** CLI: unified default `list`, filter flags (`-i` / `-c` / `-o`), IST timestamps, `EOB` complete-by, color semantics for overdue/done, and `delete` by task id.

*Reading order:* Executive Summary → Success Criteria → Product Scope → User Journeys → Domain & Innovation (placeholders) → CLI Tool Specific Requirements → Project Scoping → Functional Requirements (capability contract) → Non-Functional Requirements.

## Executive Summary

This project delivers a **Windows command-line to-do app** for **personal productivity**: capture tasks as they appear during the day, keep them in a **single local list**, and return to a **trustworthy overview** without leaving the terminal. Each task records **created time**, **complete-by (deadline) time**, and clear **open vs. completed** state. `**todo list` with no filter flags shows all tasks** (complete and incomplete) in **one table**; users **narrow the view** with `**--incomplete` (`-i`)** for open work only, `**--completed` (`-c`)** or the `**completed`** subcommand for done items only, and `**--overdue` (`-o`)** for incomplete tasks that are past **complete-by**. On **interactive color-capable** terminals, **overdue** incomplete rows may use **red**, **completed** rows **green**, and **OPEN** rows unstyled; **STATUS** labels (**OPEN** / **OVERDUE** / **DONE**) remain authoritative—**never color alone** (see **NFR-A2**). **Complete-by** accepts **RFC 3339** datetimes or the sentinel `**EOB`**: 17:00 IST (Asia/Kolkata) on the current calendar day in IST. Created and complete-by are shown in CLI output and serialized in the JSON store using IST. Users complete work with `**done`** by task id, **remove** a task with `**delete`** by id, and use **copy-pastable affordances** on list rows (e.g. `[ ] todo done <id>`) consistent with a **checkbox-like** mental model.

The app **persists** the task list to **file-based storage**, **saves periodically**, and may save on mutation as implemented—reducing loss from **accidental shutdown** and aligning with the **crash-safe / recovery** posture from elicitation.

**Primary intent:** reduce **“I forgot that random thing”** anxiety by making **pending work, deadlines, and completion** explicit in a **fast, minimal CLI** for **solo use on one machine** (v1).

**Non-goals for positioning:** this is a **learning and practice** build first; it is **not** justified by beating commercial or hosted alternatives. Success is **credible behavior** under **tight scope**, not category leadership.

### What Makes This Special

**Honest purpose:** the differentiator is not market novelty—it is **learning Go and CLI product development** with **speed and simplicity** as the main constraint. **What still has to feel “real”** is the **behavioral contract**: **deadline-carrying tasks**, **automatic overdue surfacing** (including **dedicated overdue-only** and **color + text** emphasis), **frictionless completion** and **single-task deletion**, **flexible list views** (all tasks by default; **filtered** incomplete / completed / overdue on demand), **IST-grounded times** for this build, and **durable persistence with periodic saves** plus **clear success/error feedback**—so the exercise produces software you can **actually trust for your own list**, not a throwaway demo. A **Phase 2** interactive **TUI mode** (`todo tui`) adds a full-screen keyboard-driven view alongside the non-interactive subcommands, built on `charmbracelet/bubbletea`; the non-interactive commands remain the primary interface and are unchanged. A **Phase 3** web interface (`todo serve`) exposes a REST API on localhost and serves a **React** single-page application, providing a browser-based GUI that reuses all existing domain and persistence logic; the CLI commands and TUI remain fully functional alongside the server.

## Project Classification


| Dimension           | Classification                                                                                                                                                                                                     |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Project type**    | **CLI application + Web application** — local-first; Windows CLI (Phases 1–2) plus a `todo serve` HTTP API with React web UI (Phase 3). Single-machine, no remote sync in v1.                                      |
| **Domain**          | **Personal productivity** (general-purpose task tracking).                                                                                                                                                         |
| **Complexity**      | **Low** regulatory and market complexity; **operational** attention to **data integrity**, **unambiguous lifecycle**, **list filters** (all / incomplete / completed / overdue), and **safe destructive actions**. |
| **Project context** | **Greenfield** product definition with **fixed implementation constraints** (Go, Windows CLI, file-based storage).                                                                                                 |
| **Audience (v1)**   | **Solo operator** on one machine; no multi-user or sync requirements unless explicitly added later.                                                                                                                |


**Traceability — embedded requirements**

1. **Default list (no flags):** `**list`** shows **all** tasks (incomplete and completed) in **one** table; optional **flags** restrict to **incomplete only**, **completed only**, or **overdue incomplete only**.
2. **Completed / incomplete / overdue views:** user can **focus** on **open work**, **done work**, or **late open work** via `**list`** flags and/or the `**completed`** subcommand.
3. **Timestamps:** each to-do **stores and displays** **created** and **complete-by** in **IST (Asia/Kolkata)** in CLI and JSON; **complete-by** input supports **RFC 3339** and `**EOB`** (17:00 IST, current IST calendar day).
4. **Persistence cadence:** the application **saves the task list to disk on a recurring basis** to reduce loss from **accidental shutdown**, in addition to explicit mutation-driven saves if applicable.

## Success Criteria

### User Success

- **Overdue is never ambiguous:** in **list** output, any task that is **open** and **past its complete-by time** is **immediately obvious** via **STATUS** (and optional **color** in TTY): **OVERDUE** vs **OPEN** vs **DONE** is always readable without relying on color alone.
- **Important work surfaces:** users can **notice** late work using the **full** list, `**list -i`**, or `**list -o`** as needed—**overdue** rows stay **scannable** (text + optional red emphasis).
- **Minimum viable trust:** users can **record** tasks (including `**EOB`** deadlines), **see** **created** and **complete-by** in **IST**, **complete** and **delete** by id, and **switch** views (**all** / **incomplete** / **completed** / **overdue incomplete**) without losing the **checkbox-like** row affordances.
- **Closure without surprise:** **mutating** actions give **unambiguous** CLI feedback; **periodic saves** plus **sound persistence** mean **accidental shutdown** does not routinely mean **silent loss** of the list.

### Business Success

- **Learning outcome:** deliver a **small, coherent** codebase that implements the **full agreed scope** as **MVP**—proof of ability to ship **end-to-end** CLI + **file-backed** state, not a partial demo.
- **Usefulness bar:** the app is **usable as your own** basic to-do tool for **recording and tracking** day-to-day tasks—not only a tutorial exercise.

### Technical Success

- **Scope completeness:** **all** requirements captured in the Executive Summary (including **traceability** items 1–4) are **implemented and test-covered** at the level appropriate for **core logic** (per `project-context`: unit tests on **business rules**, not brittle I/O details).
- **Data integrity posture:** persistence follows the **elicitation** line—**crash-safe writes**, **recovery posture** (backup / last-good / documented backup), **periodic** disk saves, and **clear** error reporting on failure.
- **Platform fit:** runs as a **Windows CLI** app with **stdin/stdout** behavior per `project-context`.

### Measurable Outcomes


| Outcome                | Signal                                                                                                                                                                                                                                |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Overdue clarity        | **100%** of synthetic **incomplete** tasks **past complete-by** appear **OVERDUE** in `**list`** / `**list -i`** / `**list -o`** under test scenarios (and **not** when completed).                                                   |
| List filter rules      | **Unfiltered** `list` includes **complete and incomplete**; `**list -c`** / `**completed`** show **only** completed; `**list -i`** only incomplete; `**list -o`** only overdue incomplete—verified by tests or scripted CLI sessions. |
| Timestamp fidelity     | Every task **stores and displays** **created** and **complete-by** in **IST**; `**EOB`** resolves as specified; round-trip **consistent** for those fields in persistence tests.                                                      |
| Resilience to shutdown | After **normal** periodic save + mutation saves, **forced exit** scenarios **do not** leave an **empty or corrupt** store as the only artifact (per chosen persistence strategy).                                                     |
| Learning completeness  | **MVP checklist** (full scope) **done**—no required feature flagged “later” for this release.                                                                                                                                         |


## Product Scope

### MVP — Minimum Viable Product

**Phase 1** ships the full documented capability set: **FR1–FR25** and the **Non-Functional Requirements** below, with behavior grounded in **User Journeys** and **CLI Tool Specific Requirements**. **Traceability** items (1–4) in the Executive Summary remain the product’s original asks. **Stack:** **Go**, Windows **CLI**, **file** storage, **standard** Go project layout.

### Growth Features (Post-MVP)

- **Phase 2 — Interactive TUI mode:** `todo tui` subcommand providing a full-screen scrollable task list with arrow-key navigation, space-to-toggle completion (including un-complete), filter switching, and clean-exit flush — built on `charmbracelet/bubbletea` + `bubbles` + `lipgloss`. Reuses existing domain, store, lock, and autosave surfaces. Defined in Epic 6.
- **Phase 3 — Web Interface:** `todo serve` subcommand starts a localhost HTTP server exposing a REST API (`/api/tasks`). A React + Vite single-page application is embedded in the binary and served from the root path, providing a browser GUI for viewing, creating, completing, and deleting tasks. Reuses all existing `internal/domain/`, `internal/store/`, and `internal/config/` packages. Defined in Epics 7 and 8.
- **Further post-Phase-3 work:** Not specified. Scope is Phase 3 until you explicitly add follow-on goals.

### Vision (Future)

- **Open.** Possible later directions beyond Phase 2 (e.g. sync, categories, multi-pane TUI layouts, mouse support, in-TUI add/edit/delete) are **out of scope** until you define a new phase. The Phase 2 TUI (`todo tui`, Epic 6) is now defined and in scope.

## User Journeys

### Journey 1 — Primary user, happy path (“capture → scan → complete”)

**Opening:** You’re at the Windows terminal between meetings. Tasks are piling up in your head.  
**Rising action:** You **add** a task with text and a **complete-by** time (or `**EOB`**); the list shows created and complete-by in IST. You scan `**list`** (everyone on one screen) or `**list -i**` when you want **open work only**—**overdue** items are **obvious** (**STATUS** + optional **color**). You use the **checkbox-like** control beside a row to mark something **done**; you can `**delete`** a mistaken row by id.  
**Climax:** You trust the list—it’s **current**, **readable**, and you can **focus** the view without losing sight of the full set when needed.  
**Resolution:** You close the terminal knowing **what’s done vs open** is clear, and **filters** match your intent (all / active / done / late).

### Journey 2 — Primary user, “important thing is overdue” (emotional aha)

**Opening:** You feel vague stress—something mattered and you’re not sure where it sits.  
**Rising action:** You open `**list`** (or `**list -i`** / `**list -o`**). An item you care about is **past complete-by** and **flagged** as **OVERDUE** (and may appear **red** in color TTY)—you **notice** it immediately.  
**Climax:** The **overdue signal** is unmistakable; you don’t have to hunt or interpret.  
**Resolution:** You either **complete** it or **adjust** how you handle it next time—either way the product did the job: **surfacing risk** before it becomes a silent miss.

### Journey 3 — Primary user, “what did I finish?” (day review)

**Opening:** End of day—you want a **quick read** on productivity, not a second full inbox.  
**Rising action:** You run `**list -c`**, `**completed`**, or scan the **unfiltered** list for **DONE** rows. You see what you finished in that view.  
**Climax:** You get **closure** from **completed** work while still being able to see **everything** when you run **plain** `list`.  
**Resolution:** **All-tasks** vs **filtered** views match the mental model: **overview** vs **focused review** (active, done, or overdue-only).

### Journey 4 — Primary user, edge case (trust break / recovery)

**Opening:** The machine **dies** mid-session or you fat-finger a destructive action.  
**Rising action:** On restart, you expect **no silent surprise**: either the **last good list** is there, or you get a **clear error** and a **documented** recovery path (backup / last-known-good per elicitation). Mutations said **success** or **failure** explicitly.  
**Climax:** You don’t get an **empty file** as the only outcome without explanation.  
**Resolution:** You **trust** turning the app back on for real work.

### Journey Requirements Summary


| Theme        | Required capabilities                                                                                                                    |
| ------------ | ---------------------------------------------------------------------------------------------------------------------------------------- |
| Work surface | `**list`** default = **all** tasks; `**-i` / `-c` / `-o`** filters; **overdue** emphasis; **checkbox-like** complete; `**delete`** by id |
| Time model   | **Created** + **complete-by** on every task (**IST**); `**EOB`** = 17:00 IST same day; overdue = open + past complete-by                 |
| Views        | **Completed-only**, **incomplete-only**, and **overdue-only** via **flags** / `**completed`**                                            |
| Trust        | **Periodic** saves; **safe** persistence; **clear** feedback; **recovery** story                                                         |


**Out of scope for v1 journeys (unless requirements change):** multi-user, admin, API, support agent, remote sync.

## Domain-Specific Requirements

**None for v1.** Domain classification is **personal productivity** with **low** complexity—no industry regimes (e.g. HIPAA, PCI-DSS) apply to this **local, solo** CLI. Local file handling and trust are covered under **Security** NFRs and persistence **elicitation** in frontmatter.

## Innovation & Novel Patterns

**None claimed for v1.** The product is an **execution / learning** MVP: a familiar task-list **shape** delivered credibly via **CLI + file storage** on Windows. Differentiation is **disciplined scope and trustworthy behavior**, not novel category invention—see **Executive Summary** and **Project Scoping & Phased Development**.

## CLI Tool Specific Requirements

### Project-Type Overview

This product is a **Windows CLI** application (`cli_tool`): **mostly interactive** use in a terminal session—users **add**, **list** (with **filter flags**), **toggle completion**, **delete** tasks by id, and **open completed-focused views** through **commands**, not primarily through unattended batch pipelines. **Human-facing list and status output is plain text** for **v1**; the **on-disk task store** may use **JSON** (or similar) as an implementation detail—**not** a general “JSON export API” requirement unless added later. Operational behavior (paths, persistence cadence, etc.) is driven by a **config file** rather than only hard-coded defaults. **Shell completion** (e.g., **PowerShell** tab completion for subcommands/flags) is **in scope for MVP** to reduce friction for repeat use.

**Explicitly out of scope for v1 (per project-type `skip_sections`):** separate **visual design system**, abstract **UX principle** essays, and **touch** interaction patterns—the experience is **terminal-native**.

### Technical Architecture Considerations

- **I/O:** All user-visible results go to **stdout** as **plain text**; **errors and diagnostics** use **stderr** (aligned with `project-context`).
- **State:** Task data remains in **Windows file storage**; **periodic save** and **crash-safe** write strategy are **implementation details** but must satisfy **Success Criteria** and **elicitation** notes.
- **Interactivity:** Two supported interactivity tiers:
  1. **Non-interactive subcommands (Phase 1 / primary):** `add`, `list`, `done`, `delete`, `completed`, `purge` — human-in-the-loop with **checkbox-like** completion affordance per FR12; predictable exit behavior for scripting.
  2. **Interactive TUI (Phase 2):** `todo tui` — full-screen raw-terminal mode, arrow-key navigation, space-to-toggle, filter switching. Requires a TTY; non-TTY invocation exits non-zero with a clear stderr message (NFR-A3). Phase 1 commands remain unchanged and continue to work without a TTY.

### Command structure

- **Invocation model:** One **executable** with **subcommands**—must cover at minimum: `**add`** (with **complete-by**, including `**EOB`** and **RFC 3339**), `**list`** (**all tasks** by default; `**--incomplete` / `--completed` / `--overdue`** mutually exclusive filters), `**done`** (mark complete by id), `**delete`** (remove one task by id), `**completed`** (or equivalent **completed-only** path), `**purge`** / destructive bulk flows as implemented, and **configuration** / **help**.
- **Discoverability:** **Help** (`--help` / `help` subcommand) documents **commands**, **flags**, **config file location**, and **examples** for the **happy path**.
- **Completion affordance:** Listing must support **per-row completion interaction** as specified in the Executive Summary (exact mechanism—e.g., key-driven toggle vs. numeric selection—is **implementation detail** but must match the **checkbox-like** mental model).

### Output formats

- **v1:** **Plain text only** for all **list**, **status**, and **confirmation** output.
- **Formatting:** Sufficient **structure** (columns, labels, **overdue** markers) for **scannability**; no requirement for **rich markup** or **HTML**.
- **Future:** Optional **machine-readable list interchange** (e.g. JSON lines on stdout) is **not** required for MVP unless you add it in a later phase; **on-disk** JSON for the task file is **implementation**, not that interchange.

### Config schema

- **Source of truth:** A **config file** (format TBD—e.g. JSON, YAML, TOML—chosen to fit Go ecosystem and simplicity).
- **Typical keys (non-exhaustive):** **task store / data file path**, **autosave / periodic save interval**, optional **display** toggles that affect **plain-text** listing (e.g. **date/time format**), paths for **backup** / **last-good** behavior if applicable.
- **Precedence:** Document order: **defaults** → **config file** → **CLI flags** (if any flags override config for session).
- **Failure behavior:** **Invalid config** must yield a **clear error** on stderr and **non-zero exit**; must not **silently** corrupt task data.

### Scripting support

- **MVP emphasis:** **Interactive** use first.
- **Shell completion:** **Tab completion** for **subcommands** and key **flags** is **required for MVP** on Windows (**PowerShell** as primary; document any **cmd** limitations).
- **Automation:** Non-interactive **batch** scenarios (e.g. piping, full CI-style runs) are **not** a v1 goal; however, individual invocations should return **consistent exit codes** (**0** success, **non-zero** on user-visible errors) so **simple scripting** remains possible without a formal API.

### Implementation Considerations

- **Standard Go layout** per `project-context`; **unit tests** focus on **business logic** (overdue rules, visibility rules, persistence round-trips).
- **Concurrency:** Document **single-writer** assumption for v1; if multiple processes are possible, behavior must be **defined** or **locked** per earlier elicitation.
- **Documentation shipped with the tool:** How to **install** completion, where the **config** lives, and how to **recover** from a bad file or crash.

## Project Scoping & Phased Development

### MVP Strategy & Philosophy

**MVP Approach:** **Execution / learning MVP**—ship a **complete, end-to-end** CLI to-do that implements **100% of the documented scope** as **Phase 1**, proving **Go + Windows CLI + file persistence** with **real daily usability** (not a partial tutorial). Success is **validated learning** (you can build and maintain it) plus **credible behavior** (trust the list).

**Resource Requirements:** **Solo developer** (you), **intermediate** skill level per project config; **no** dedicated QA/UX/ops roles assumed. Scope assumes **focused implementation** and **tests on core logic** rather than large automation matrices.

### MVP Feature Set (Phase 1)

**Core User Journeys Supported:**

- Journey 1 — **Capture → scan → complete** (unfiltered `list`, filters as needed, checkbox-like done, **delete** by id).
- Journey 2 — **Overdue on something important** (unmistakable overdue treatment).
- Journey 3 — **Day review** (dedicated completed view).
- Journey 4 — **Recovery / trust** (periodic save, safe persistence, clear errors).

**Must-have capabilities:** **FR1–FR25** (functional contract). **Non-goals:** scope expansion beyond this PRD for Phase 1.

### Post-MVP Features

**Phase 2 (Post-MVP):** **Not defined.** Intentionally **empty** until you choose follow-ons (e.g. JSON output, richer TUI, categories, sync).

**Phase 3 (Expansion):** **Not defined.** Same as above—only after you close MVP and decide the next bet.

### Risk Mitigation Strategy

**Technical Risks:** Highest risk is **data loss / ambiguous state** (crash mid-write, concurrent processes, bad config). **Mitigation:** **atomic writes**, **backup/last-good** posture, **clear stderr** on failure, **documented** recovery, **single-writer** stance for v1, **tests** on overdue rules, **list filter** semantics, and persistence round-trips.

**Market Risks:** **Not applicable** as a commercial launch—this is a **learning** product. “Market” success is replaced by **personal usefulness** + **learning outcomes**.

**Resource Risks:** **Solo time** is the constraint. **Mitigation:** **no scope expansion** beyond this PRD for Phase 1; defer anything not listed to **Phase 2 TBD**; prioritize **core journeys** if you must cut **only** non-documented completion work (you have not asked to cut anything).

## Functional Requirements

### Task identity & content

- **FR1:** The user can **create** a task with human-readable description text.
- **FR2:** The user can **set a complete-by (deadline) time** for a task when it is created or updated (as supported by the product), including **RFC 3339** datetimes and the `**EOB`** sentinel meaning **17:00 IST (Asia/Kolkata)** on the **current IST calendar day**.
- **FR3:** The product **records a created timestamp** for each task.
- **FR4:** The user can **view** each task’s **created** and **complete-by** times in views where that task appears.

### List views & visibility

- **FR5:** The user can **view a unified task list** ( `**list`** with **no filter flags** ) that includes **both incomplete and completed** tasks in **one** table.
- **FR6:** The user can **view** a list that includes **only incomplete** tasks using a **dedicated flag** (e.g. `**--incomplete` / `-i`**), only completed tasks using a flag and/or subcommand (e.g. `**--completed` / `-c`**, `**completed**`), and **only overdue incomplete** tasks using a **flag** (e.g. `**--overdue` / `-o`**). **Filter flags** that narrow the list are **mutually exclusive** where applicable.
- **FR7:** The user can **tell** which tasks are **completed** vs **incomplete** in any list view where both may appear (e.g. **STATUS** column and/or **row styling** consistent with **NFR-A2**).

### Overdue & emphasis

- **FR8:** The product **determines** whether an **incomplete** task is **overdue** (complete-by time is **before** the current time, per the product’s **timezone rules**).
- **FR9:** The user can **see at a glance** which **incomplete** tasks are **overdue** whenever those tasks appear in `**list`** output (consistent **STATUS** / markers; optional **TTY color** when enabled).
- **FR10:** **Overdue** incomplete tasks are **distinguished** from **not-yet-due** incomplete tasks in `**list`** output (textual distinction always; **color** may **add** emphasis when not disabled by environment).

### Completion interaction

- **FR11:** The user can **mark an incomplete task as completed** while reviewing tasks in a **list-oriented** interaction.
- **FR12:** The user can **recognize** how to **toggle completion** for each listed task (one **clear completion affordance** per task row in supported list views).

### Persistence & durability

- **FR13:** The product **persists** the task collection to **disk** so it survives process restarts.
- **FR14:** The product **saves** task data to disk **periodically** (not only when the user exits), according to rules defined by the product.
- **FR15:** The product **avoids** presenting a **silent total loss** of the task list without explanation when a **recoverable** error occurs during load or save (aligned with the **trust** journeys and elicitation).

### Mutating operations & feedback

- **FR16:** The user receives **clear success or failure indication** after **mutating** operations (create, complete, destructive actions, etc.).
- **FR17:** The user must **confirm** **destructive** operations that can **bulk-delete** or **wipe** a large portion of task data **before** they take effect.

### Configuration

- **FR18:** The user can **supply operational settings** (e.g., storage location, save cadence) through a **configuration file**.
- **FR19:** When configuration is **invalid**, the user receives a **clear error** and the product **does not** silently proceed as if configuration were valid.

### Command-line experience

- **FR20:** The user can **request help** that explains **available commands**, **options**, and **configuration** location.
- **FR21:** The user can use **shell tab completion** for **subcommands** and **key flags** on Windows (**PowerShell** as the primary documented shell).
- **FR22:** The process **returns a zero exit status** on successful completion of a command and a **non-zero** status when the user-facing outcome is an **error** (as defined by the product).

### Concurrency & ownership (v1)

- **FR23:** The product’s documented behavior explains **whether multiple simultaneous instances** are supported; if not, the user understands **constraints** or sees **defined** behavior when conflicts arise.

### Timezone representation

- **FR24:** **Created** and **complete-by** times are **presented** to the user and **serialized** in the persisted task data using **IST (Asia/Kolkata)** for this product version, unless a future phase documents a different policy.

### Destructive operations (single task)

- **FR25:** The user can **permanently remove** a **single** task **by id** (`**delete`**) **without** the same **confirmation** model as **bulk** destructive operations (**FR17** still governs **purge**-class actions).

### Interactive TUI mode (Phase 2)

- **FR26:** The user can launch a full-screen interactive TUI with `todo tui`; the TUI renders the same unified task set that `list` (no flags) shows by default.
- **FR27:** Inside the TUI, the user can navigate the task list with arrow keys (↑/↓), page keys (PgUp/PgDn), and Home/End; the selected row is visually indicated.
- **FR28:** Inside the TUI, the user can toggle a task's completion state (incomplete → done, done → incomplete) by pressing Space on the selected row; the toggle is persisted via the existing domain and autosave layers (no second write path).
- **FR29:** Inside the TUI, the user can filter the visible list to: all tasks (`a`), incomplete only (`i`), completed only (`c`), overdue incomplete only (`o`), matching the semantics of `list` filter flags.
- **FR30:** Inside the TUI, the user can reload the task list from disk (`r`) and toggle a help overlay (`?`) listing key bindings; quit with `q` or `Esc` flushes any pending autosave and releases the store lock before exit.
- **FR31:** If `todo tui` is invoked when stdout is not a TTY, the process exits non-zero with a clear message on stderr explaining that TUI mode requires an interactive terminal.

### Web Interface (Phase 3)

- **FR32:** The user can start a local HTTP server with `todo serve`; navigating to `http://localhost:{port}` in a browser loads the React web UI.
- **FR33:** In the web UI, the user can view the task list, including STATUS (OPEN / OVERDUE / DONE), description, created time, and complete-by time for each task.
- **FR34:** In the web UI, the user can filter the task list to: all tasks, incomplete only, completed only, and overdue incomplete only — matching the semantics of the CLI `list` filter flags.
- **FR35:** In the web UI, the user can create a new task by providing a description and complete-by time.
- **FR36:** In the web UI, the user can mark an incomplete task as complete, and a completed task as incomplete (toggle), matching the TUI's bidirectional toggle behaviour.
- **FR37:** In the web UI, the user can delete a single task. A confirmation step is required before deletion takes effect.
- **FR38:** Overdue incomplete tasks are visually distinct in the web UI via a text label (OVERDUE), consistent with the non-color-only principle of **NFR-A2**.

## Non-Functional Requirements

### Performance

- **NFR-P1 (interactive responsiveness):** For a task collection of **up to 500** open and completed tasks on a typical developer-class Windows machine, **list** (including **unfiltered** and **filtered** views) and **toggle-complete** flows in the **primary** interactive path complete in **under 1 second** at the **95th percentile** (excluding first-time cold start and antivirus interference outside the app’s control). This budget extends to the TUI render path: initial render and each keystroke-driven re-render of up to 500 tasks must complete within the same 1-second P95 budget.
- **NFR-P2 (predictable saves):** **Periodic** saves are **bounded** so they do not freeze the UI/session for more than **500 ms** at P95 under the same assumptions, or the product **documents** longer pauses and **when** they occur. Inside the TUI session, the autosave ticker must not freeze the render loop for more than 500 ms at P95 (same bound as the non-interactive path).
- **NFR-P3 (startup):** Cold start to first **usable** prompt (or first command completion) is **under 2 seconds** at P95 on the same class of machine, excluding external shell configuration.

### Security

- **NFR-S1 (local-only v1):** The product **does not** open **network listeners** in its CLI commands or **send task content** over the network. The exception is `todo serve` (Phase 3), which intentionally opens an HTTP listener on **localhost only** by default; external-facing binding requires explicit user configuration (see **NFR-S4**).
- **NFR-S2 (path safety):** Configuration and file paths are **validated** so the task store cannot be written via **obvious path traversal** or **unexpected drive roots** relative to the configured location (exact rules documented with the implementation).
- **NFR-S3 (secrets):** The product **does not require** storing **passwords or API keys** for **v1**; if optional future auth were added, it would be a **new** requirement.
- **NFR-S4 (server locality):** `todo serve` binds to `127.0.0.1` (localhost) by default. Binding to `0.0.0.0` or a non-loopback interface requires explicit configuration via the `server.host` TOML config key. No authentication is required for the localhost-only default, consistent with the single-user, single-machine model.

### Scalability

- **Omitted:** Not applicable for **v1**—**single user**, **single machine**, **local file**. Growth scenarios are **out of scope** until explicitly targeted.

### Accessibility

- **NFR-A1 (keyboard-first):** Core flows (**add**, **list**, **complete**, **delete**, **view completed** / **filtered lists**, **help**) are **operable without a pointing device**, consistent with a **CLI** product. The TUI mode is keyboard-first by design; all navigation and mutation use named key bindings documented in the help overlay (FR30).
- **NFR-A2 (terminal presentation):** Visual aspects of **contrast and font size** follow the **host terminal** settings; the product **does not** rely on **color alone** as the **only** overdue signal (a **secondary** cue such as **label** or **marker** accompanies color when color is used). NFR-A2 holds inside the TUI: STATUS labels (OPEN / OVERDUE / DONE) render as text on every visible row; lipgloss color is decoration only and must never be the sole overdue signal.
- **NFR-A3 (TUI TTY guard):** `todo tui` invoked when stdout is not a TTY (e.g., piped, redirected, or a dumb terminal) exits with a non-zero code and writes a clear explanation to stderr. No partial TUI output is emitted to stdout in this case.

### Integration

- **Omitted:** **No** mandatory integrations with external services or identity providers in **v1**.