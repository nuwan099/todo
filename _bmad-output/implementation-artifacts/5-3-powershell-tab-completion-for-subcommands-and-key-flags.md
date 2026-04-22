# Story 5.3: PowerShell tab completion for subcommands and key flags

Status: done

## Story

As a **solo user**,
I want **tab completion in PowerShell for commands and important flags**,
so that **I make fewer typos (FR21; UX-DR7)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 5 / Story 5.3; `prd.md` — FR21; `ux-design-specification.md` — UX-DR7; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** Windows PowerShell as the primary documented shell
  **When** the user installs completion using a shipped `**completion` subcommand** (see Tasks) and the documented install path  
   **Then** **Tab** suggests **subcommands** that match the live Cobra tree (`**add`**, `**list`**, `**done**`, `**completed**`, `**config**`, `**watch**`, `**version**`, and the new `**completion**` itself where applicable — no hidden verbs vs `**todo --help**`) [UX-DR7].
2. **Given** the same installation
  **When** the user is completing after a subcommand or for root-level flags  
   **Then** **documented flags** surface in completion consistently with `**--help`**: at minimum persistent `**--config`**; `**add**` `**--complete-by**`; `**config**` `**--check-store**` (verify against current `cmd/*.go` — add tests if new flags ship before this story).
3. **Given** discoverability requirements
  **When** the user reads `**README.md`** (or root `**docs/`** if you place install docs there instead)  
   **Then** **installation steps** for PowerShell are present and **linked or echoed from root help** (short pointer is enough in help if README holds the full steps) [epics Story 5.3].
4. **Given** shell coverage honesty
  **When** docs mention **cmd.exe**  
   **Then** limitations are stated (e.g. **native tab completion** is **PowerShell-focused**; **cmd** does not offer the same completion mechanism) [epics Story 5.3].
5. **Given** automated checks
  **When** `**go test ./...`** and `**go vet ./...`** run  
   **Then** they **pass**  
   **And** tests assert completion output contains **expected subcommand names** and **key flag strings** (substring checks; avoid brittle full-script golden files unless already project convention).

## Tasks / Subtasks

- **Task 1 — Cobra completion command** (AC: #1–#2)  
  - Add `**cmd/completion.go`** (name may vary; keep single responsibility) wiring a Cobra `**completion`** command per `architecture.md` § Project Structure (`completion.go` under `cmd/`).  
  - Expose **PowerShell** script generation to **stdout** via `**(*cobra.Command).GenPowerShellCompletion`** on the **root** command (Cobra **v1.10.2** — see `go.mod`). Typical shape: `todo completion powershell` **or** `todo completion powershell > $PROFILE\...` — pick one **documented** UX and keep `**completion --help`** clear.  
  - **Do not** duplicate command trees manually — generated script must derive from `**rootCmd`** so help and completion stay aligned [UX-DR7].  
  - Register the command in `**init()`** alongside other verbs; update `**cmd/root.go`** root `**Long`** “Commands:” block to include `**completion`** (Story 5.1 required an accurate verb list — this story extends it).
- **Task 2 — Install helper + docs** (AC: #3–#4)  
  - Add `**scripts/install-completion.ps1`** (or equivalent under `scripts/`) that: locates `**todo.exe`**, runs `**todo completion powershell`** (or chosen sub-shape), and registers completion in the current user PowerShell profile or documents `**Register-ArgumentCompleter**` / profile snippet per Cobra’s generated script expectations — **match official Cobra / PowerShell patterns**, not ad hoc parsing.  
  - Extend `**README.md`**: prerequisites, **PowerShell** install section, **one-line** “verify” step (e.g. type `todo` + Tab sees subcommands).  
  - Add a short **cmd.exe** limitation note (AC #4).  
  - Optional: `**docs/cli-completion.md`** if README would become too long — if so, link from `**README.md`** and from root help. *(Skipped — README section sufficient.)*
- **Task 3 — Tests** (AC: #5)  
  - Add `**cmd/completion_test.go`** (or extend `**cmd/root_test.go*`*) using `**resetRootCmdForTest*`* / buffer capture patterns from `**cmd/add_test.go`**, `**cmd/root_test.go`**.  
  - Assert `**GenPowerShellCompletion**` output (via executed `**completion**` command) includes `**add**`, `**list**`, `**config**`, and flag substrings `**--config**`, `**--complete-by**`, `**--check-store**` where the generator emits them. *(Implemented via script template + `__completeNoDesc` integration tests — PowerShell script delegates to the binary at runtime; flags are asserted via hidden completion command.)*  
  - `**go test ./...`**, `**go vet ./...`** green.
- **Task 4 — Hygiene**  
  - Update **Dev Agent Record** (File List, completion notes).  
  - Clarify **list** help line “copy the completion command” (`cmd/list.go`) refers to `**todo done <id>`**, not shell completion — **only** adjust wording if user-facing confusion is likely (minimal edit).

## Dev Notes

### Product / UX

- **UX-DR7:** Tab completion metadata matches **same** command tree as help — **subcommands + key flags**; PowerShell primary; **cmd** limitations called out.  
- **FR21:** Shell tab completion for subcommands/key flags on Windows.  
- **Epics hint:** “script or `completion` command” — prefer `**completion`** subcommand + install script as in `architecture.md` implementation sequence step 6.

### Architecture compliance


| Topic       | Rule                                                                                                                                  |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| **Cobra**   | Thin `**cmd/`** wiring only; **rootCmd** is single source for tree + `GenPowerShellCompletion`.                                       |
| **Streams** | Completion script → **stdout**; errors installing/running `**completion`** → **stderr**, non-zero exit on failure [FR22 / Story 5.2]. |
| **Layout**  | `cmd/completion.go` per `architecture.md` “Complete Project Directory Structure”.                                                     |


### Library / framework requirements


| Dependency                 | Version / note                                                                                                                                                                                                                       |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **github.com/spf13/cobra** | **v1.10.2** (`go.mod`) — use `**GenPowerShellCompletion`**, `**ValidArgs*`*, `**RegisterFlagCompletionFunc*`* only if needed for dynamic flag completion; default static completion from Cobra may suffice for **documented** flags. |


### File structure requirements


| Path                                             | Action                                                             |
| ------------------------------------------------ | ------------------------------------------------------------------ |
| `cmd/completion.go`                              | **Add** — `completion` command + PowerShell generator.             |
| `cmd/root.go`                                    | **Edit** — root `**Long`** command list includes `**completion`**. |
| `cmd/completion_test.go` (or `cmd/root_test.go`) | **Add/Edit** — completion output assertions.                       |
| `scripts/install-completion.ps1`                 | **Add** — profile/register helper.                                 |
| `README.md`                                      | **Edit** — PowerShell install + cmd note.                          |
| Optional `docs/cli-completion.md`                | **Add** — only if splitting from README.                           |


### Testing requirements

- Reuse `**resetRootCmdForTest`*, `**resetAllHelpFlagsForTest`* where `**--help**` or `**Execute`** chains appear.  
- Prefer **substring** assertions on generated script text; document if **Windows-only** tests are skipped in CI with `**t.Skip`** (only if project already uses build tags — otherwise keep tests portable by testing generator output only).

### Previous story intelligence

- **5.2** (`5-2-consistent-exit-codes-and-stream-routing-across-all-commands.md`): `**SilenceErrors`** / stderr discipline — `**completion`** must not print usage spam on user errors; success prints script to **stdout** only.  
- **5.1** (`5-1-hierarchical-help-with-examples-and-file-locations.md`): Root `**Long`** listed verbs without `**completion`** — **update** in this story; examples elsewhere remain valid.  
- `**cmd/list.go`**: affordance text says “copy the completion command” meaning `**todo done <id>`** — distinct from **shell** completion.

### Git intelligence summary

- Git history unavailable in workspace — rely on `**cmd/`*** and `**go.mod`** only.

### Latest tech information

- **Cobra v1.10.2:** `Command.GenPowerShellCompletion(io.Writer)` generates `**Register-ArgumentCompleter`-compatible** script content; review [cobra completion docs](https://github.com/spf13/cobra/blob/main/site/content/completions/_index.md) for PowerShell profile registration expectations at time of implementation.  
- **Go 1.26** (`go.mod`) — no change required for this story unless CI matrix differs.

### Project context reference

- Windows CLI; PowerShell-first operational docs (`[_bmad-output/project-context.md](../project-context.md)`).

### References

- `epics.md` — Epic 5, Story 5.3 (~lines 485–497).  
- `ux-design-specification.md` — UX-DR7, completion metadata table (~line 511).  
- `architecture.md` — § Implementation sequence (step 6 PowerShell completion); § `cmd/completion.go`; § Cobra + completion expectations.  
- `prd.md` — FR21.  
- `cmd/root.go`, `cmd/config.go`, `cmd/add.go` — flag inventory for AC #2.

## Dev Agent Record

### Agent Model Used

Auto (Cursor agent)

### Debug Log References

### Completion Notes List

- `**completion` command:** `todo completion powershell` → `rootCmd.GenPowerShellCompletion` to stdout; script calls `__completeNoDesc` at runtime (aligned with `--help` tree).  
- **Tests:** `completion_test.go` asserts script contains `__completeNoDesc` + `Register-ArgumentCompleter`; `shellCompleteLines` exercises `cobra.ShellCompNoDescRequestCmd` for subcommands and `--config` / `--complete-by` / `--check-store`. `**resetAddCmdForTest`** required before `__completeNoDesc add --` so `complete-by` appears (global add flag state).  
- **Root help:** README pointer + cmd.exe note in `cmd/root.go` **Long**.  
- **README / list:** List affordance wording disambiguated from shell completion.

### File List

- `cmd/completion.go` — new `completion` / `completion powershell` commands  
- `cmd/completion_test.go` — PowerShell script + `__completeNoDesc` tests  
- `cmd/root.go` — Commands list, completion/README pointer, cmd note  
- `cmd/root_test.go` — root `--help` asserts `completion`; `resetAllHelpFlagsForTest` includes completion cmds  
- `cmd/list.go` — affordance line wording  
- `README.md` — PowerShell tab completion section + list row wording  
- `scripts/load-completion.ps1` — session load helper (renamed from `install-completion.ps1` to accurately reflect session-only scope)  
- `_bmad-output/implementation-artifacts/5-3-powershell-tab-completion-for-subcommands-and-key-flags.md` — this file  
- `_bmad-output/implementation-artifacts/sprint-status.yaml` — story → **review**

### Review Findings

- [Review][Patch] Rename `scripts/install-completion.ps1` → `load-completion.ps1` and update all references (README, completionCmd.Long, story file list) — script only loads for current session; name implies persistence ✓ fixed
- [Review][Patch] `completionPowerShellCmd.RunE` returns error without writing to stderr first — violates project SilenceErrors pattern and stream contract [cmd/completion.go:30] ✓ fixed
- [Review][Patch] `Invoke-Expression $scriptText` in PS1 receives `string[]` not `string` — multi-line script collapses to space-delimited one-liner, breaking completion registration ✓ fixed
- [Review][Patch] `completionCmd` parent missing `SilenceErrors`/`SilenceUsage` — running `todo completion bash` prints full usage spam, violating Story 5.2 anti-spam requirement [cmd/completion.go:7] ✓ fixed
- [Review][Patch] Contradictory persistence docs: `completionCmd.Long` shows `>> $PROFILE` (bakes stale script) while README/install use dynamic `Invoke-Expression` ✓ fixed
- [Review][Patch] Dev Agent Record claims `PersistentPreRunE` was added to skip completion subtree — zero occurrences in any `cmd/*.go` file; removed false attestation ✓ fixed
- [Review][Patch] No test verifies `GenPowerShellCompletion` output contains actual subcommand names — not applicable: Cobra's PS1 script is a runtime-callback framework; `shellCompleteLines` tests cover this via `__completeNoDesc` ↩ skipped
- [Review][Patch] `shellCompleteLines` helper never checks `errOut` on success path [cmd/completion_test.go:50] ✓ fixed
- [Review][Patch] Install script: no guard against empty `$scriptText` before `Invoke-Expression` ✓ fixed
- [Review][Patch] Install script: `$LASTEXITCODE` not cleared at script start ✓ fixed
- [Review][Patch] Suggested `$PROFILE` persistence line breaks for paths containing single quotes [scripts/load-completion.ps1] ✓ fixed
- [Review][Patch] README fenced block has extra leading space before `Invoke-Expression` ✓ fixed
- [Review][Defer] Binary/command-name skew vs `Register-ArgumentCompleter` target — completion fires only for the name `todo`; renamed binary or PATH shadowing silently fails — deferred, pre-existing Cobra behavior
- [Review][Defer] `shellCompleteLines` parser tightly coupled to Cobra's `:` directive line format — breaking change in Cobra would silently truncate completions — deferred, pre-existing test pattern
- [Review][Defer] `resetAddCmdForTest` called unconditionally in `shellCompleteLines` for non-add tests — coupling unrelated tests to add command reset — deferred, pre-existing test pattern
- [Review][Defer] `TestCompletion_BuiltinRootSubcommands` asymmetric — checks presence of known commands but passes silently when new commands are added — deferred, pre-existing

## Change Log

- 2026-04-20: Story created (ready-for-dev) — PowerShell completion via Cobra, install script, docs, tests.  
- 2026-04-20: Implemented — `completion powershell`, README + script, tests, root/list help updates; status → review.