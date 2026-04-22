---

## stepsCompleted:
  - 1
  - 2
  - 3
  - 4
  - 5
  - 6
  - 7
  - 8
  - 9
  - 10
  - 11
  - 12
  - 13
  - 14
lastStep: 14
workflowStatus: complete
inputDocuments:
  - _bmad-output/planning-artifacts/prd.md
  - _bmad-output/project-context.md

# UX Design Specification simple-demo-app-for-bmad

**Author:** prabath
**Date:** 2026-04-19

---



## Executive Summary

### Project Vision

**simple-demo-app-for-bmad** is a **Windows-first, Go-built CLI** that gives a solo operator a **trustworthy task surface** in the terminal: capture work, see **only what’s still open** by default, **feel** what’s **overdue**, and complete items with a **clear per-row “done” affordance**—without turning the terminal into a second inbox of finished noise. Success is **behavioral credibility**: honest feedback on every mutation, **stdout vs stderr** used predictably, **sensible exit codes**, **help and completion** that make the tool learnable in short sessions between other work.

The experience should follow **widely shared CLI UX norms**: subcommands and flags that read like other modern tools; `**--help` / `help`** with **short descriptions plus copy-pastable examples**; **errors on stderr** with enough context to fix the problem (bad flag, bad config path, corrupt file); **exit 0** only when the command’s job succeeded from the user’s perspective. Where the PRD calls for **PowerShell tab completion**, treat it as part of the **primary** interaction model—not an extra—for repeat users.

### Target Users

- **Primary:** You as **solo developer / knowledge worker** on **one Windows machine**, living in **PowerShell** (or cmd), adding tasks in the gaps between meetings and deep work.
- **Comfort level:** **Intermediate** CLI users: they know flags and subcommands but will not memorize the tool—so **discoverability** (help, completion, config location in help text) matters as much as raw speed.
- **Context of use:** Short, **interruptible** sessions: open terminal → **glance at default list** (active + overdue only) → **toggle done** → optionally **review completed** through the **explicit** completed-only path—then leave. Emotional goal: less “did I forget something?” and more “the overdue stuff screams at me.”

### Key Design Challenges

1. **Scannability without a GUI:** Plain-text lists must still support **at-a-glance** overdue distinction; **color may help** but cannot be the **only** signal (per NFR)—pair with **labels/markers** and stable column alignment.
2. **Interactive “checkbox” metaphor in text:** Each active row needs an obvious **complete** path that does not depend on mouse or rich UI—while staying **keyboard-first** and script-friendly enough for **exit codes** and non-interactive edge cases the PRD hints at.
3. **Trust under failure:** **Periodic + safe persistence**, **atomic writes**, and **no silent total loss**—the UX must surface **load/save/config** failures on **stderr** with **non-zero exit**, matching CLI expectations and your elicitation notes.
4. **Discoverability vs scope:** MVP is **plain text**, not JSON—but **help**, **completion**, and **documented config paths** should still make the tool feel “finished” in the way modern CLIs do.

### Design Opportunities

1. **Help as onboarding:** Structure top-level help as **commands → common examples → “where is my config/data?”** so first-run is minutes, not a readme hunt—aligned with how strong CLIs treat `--help` as the first screen.
2. **Completion as teaching:** Tab completion for **subcommands and key flags** reinforces vocabulary and reduces typos—especially valuable on Windows where users may mix shells.
3. **Two mental spaces, one binary:** **Default list = work surface**; **completed view = closure/review**—a simple narrative that matches **clarity over features** and supports a calm end-of-day ritual.
4. **Respect the terminal contract:** Consistent **stdout** for “the answer,” **stderr** for “what went wrong,” and **predictable exits**—so power users can script simple wrappers without surprises.

## Core User Experience

### Defining Experience

The **core loop** is: **see what’s still open (with overdue obvious) → act on one row → get immediate, honest feedback**—then leave or repeat. The **single most frequent** action is **scanning the default list**; the **critical** action to get right is **marking a task complete** from that list without hunting or guessing.

If we **nail one thing**, it is **trustable default list visibility**: incomplete-only, **overdue unmistakable**, **created** and **complete-by** visible where the task appears, and **mutations** that always say **success or failure** on the right stream with the **right exit code**. Everything else (completed review, config, help, completion) supports that loop.

### Platform Strategy

- **Platform:** **Windows** terminal only for v1; **primary shell:** **PowerShell** (with **tab completion** documented there first; note **cmd** limitations if any).
- **Input/output:** All interaction **inside the terminal**; **plain text** to **stdout** for “the result,” **stderr** for errors and diagnostics; **stdin** only where needed for prompts or interactive flows.
- **Offline:** **Local-first** by definition—**no network** in MVP; **file-backed** state on disk.
- **Device capabilities:** **Keyboard-first** (NFR); **no touch** or separate visual design system—**terminal-native** layout (columns, markers, optional color respecting host and **no color-only** overdue cues).

### Effortless Interactions

- **Glanceable default list:** Open the tool, run the **default list** command—**no completed clutter**, **overdue pops**, times aligned in readable columns.
- **One obvious “done” per row:** User always knows **which control** completes **which task** in list views that support completion (exact mechanism is implementation detail; **mental model = checkbox**).
- **Forgiving discovery:** `**--help`** answers “what can I do?” and “where is my data/config?” in **one place**; **tab completion** reduces memorization.
- **Automatic durability:** **Periodic saves** (and saves on mutation where implemented) happen **without** the user thinking about persistence—only **failures** need attention.

### Critical Success Moments

- **“I see it.”** User opens the default list and **immediately** spots overdue work—**first session** and **every** session.
- **“It moved.”** After **complete**, the task **leaves** the default view; user **feels** closure, not ambiguity.
- **“It didn’t lie.”** On **bad config**, **corrupt file**, or **failed save**, user gets a **clear stderr message** and **non-zero exit**—never a **silent empty** list as the only story.
- **End-of-day review:** User runs the **completed-only** path and gets **closure** without polluting the main list.

### Experience Principles

1. **Default list is the product** — Protect the **incomplete-only** view; **completed** is always **opt-in**.
2. **Overdue is a first-class citizen** — **Never ambiguous**; **never** rely on color alone.
3. **Terminal contract** — **stdout** / **stderr** / **exit code** behave like **modern CLI tools** users already trust.
4. **Every mutation speaks** — Success or failure is **explicit**; **destructive** bulk actions **confirm** first.
5. **Discoverability equals quality** — **Help**, **examples**, and **completion** are part of the **core experience**, not polish.

## Desired Emotional Response

### Primary Emotional Goals

- **Grounded control:** Users should feel **on top of their commitments**—not heroic, just **organized enough** that nothing important hides in the blur.
- **Relief from mental load:** The dominant positive feeling is **“it’s out of my head and visible”**—reducing the low-grade anxiety of **“I’m forgetting something.”**
- **Trust in the terminal:** When something fails, users should feel **respected**, not gaslit—**clear errors**, **predictable exits**, **no silent corruption** of their list.

### Emotional Journey Mapping


| Stage                                         | Desired feeling                           | What reinforces it                                                                          |
| --------------------------------------------- | ----------------------------------------- | ------------------------------------------------------------------------------------------- |
| **First discovery** (install, first `--help`) | **Capable, not lost**                     | Help reads like a **short recipe**: commands, examples, **where files live**                |
| **Core use** (default list, complete)         | **Focused, slightly urgent when overdue** | **Incomplete-only** default; **overdue impossible to miss**; **immediate** feedback on done |
| **Review** (completed-only view)              | **Quiet satisfaction**                    | Completed work is **visible on purpose**, not mixed into the working list                   |
| **After a task**                              | **Closure**                               | Item **leaves** the default surface; success message is **plain and final**                 |
| **When something goes wrong**                 | **Annoyed but oriented**                  | **stderr** explains what broke and what to try; **non-zero exit** matches expectation       |
| **Return visits**                             | **Familiar competence**                   | Same **mental model** every time: **work surface** vs **archive**                           |


### Micro-Emotions

Most critical for success:

- **Trust over skepticism** — Especially around **persistence** and **destructive** actions.
- **Accomplishment over frustration** — Completing a row should feel **decisive**, not fiddly.
- **Calm focus over anxiety** — The **default list** should **reduce** noise; **overdue** adds **healthy** pressure, not panic—because it’s **obvious**, not cryptic.

Secondary:

- **Confidence over confusion** — Help and completion make the **vocabulary** of the tool **sticky**.
- **Satisfaction over delight** — MVP wins on **dependability**, not charm.

### Design Implications


| Desired feeling               | UX approach                                                                               |
| ----------------------------- | ----------------------------------------------------------------------------------------- |
| **Control**                   | **Stable layout** (columns, labels); **one completion affordance per row**                |
| **Relief**                    | **Fast path** to add + list; **no extra steps** to see what’s still open                  |
| **Trust**                     | **stdout/stderr discipline**; **crash-safe** persistence story users can **read in help** |
| **Healthy urgency (overdue)** | **Marker + label** (and optional color); **never** overdue-as-subtle                      |
| **Closure**                   | **Completed** only via **explicit** command/option; **default** stays “current work”      |
| **Respect on failure**        | **Actionable** messages; **confirm** risky bulk deletes; **document** recovery            |


### Emotional Design Principles

1. **Clarity is kindness** — In a CLI, **confusion reads as neglect**; **obvious beats clever**.
2. **Silence is suspicion** — Users should **never** wonder whether a command **worked** or whether **data was saved**.
3. **Separate work from archive emotionally** — The **default list** is **forward motion**; **completed** is **looking back**—two different moods, two paths.
4. **Pressure without shame** — **Overdue** should feel like a **signal**, not a **judgment**—**visible**, **factual**, **fixable**.

## UX Pattern Analysis & Inspiration

### Inspiring Products Analysis

**1. GitHub CLI (`gh`)** — *Discoverability and vocabulary*

- **What it does well:** **Subcommand tree** that scales (`gh pr`, `gh issue`, …) without feeling chaotic; `**gh help`** and `**gh <cmd> --help**` stay **short at the top**, **deeper below**; **examples** are copy-pastable.
- **Relevance here:** Matches your need for **one binary, many verbs**, **help as onboarding**, and **completion-friendly** command names.

**2. Git** — *Predictable mental model + muscle memory*

- **What it does well:** Users learn **a small set of verbs** (`status`, `add`, `commit`) and compose workflows; **output** is boring in a good way—**consistent columns and labels** help scanning.
- **Relevance here:** Supports the idea that **default list** + **complete** + **separate completed view** become **habit**, not puzzle-solving.

**3. Docker / `kubectl` (representative DevOps CLIs)** — *Honest failure modes*

- **What they do well:** When things break, **stderr** usually says **what object** failed and **what to try next**; **exit codes** match scripting expectations.
- **Relevance here:** Reinforces **trust** when persistence/config/load fails—aligned with your **“no silent surprise”** journey.

**4. Ripgrep (`rg`)** — *Radical simplicity for a single job*

- **What it does well:** **Fast path** to value; **flags** feel **consistent**; **errors** don’t pollute result streams.
- **Relevance here:** A reminder that **MVP** wins when **the core loop** (here: **list → act → feedback**) is **impossible to misunderstand**.

*(Domain-adjacent: many **plain-text task** tools exist; we borrow **patterns**, not scope—your PRD already fixes **Windows + Go + file store + visibility rules**.)*

### Transferable UX Patterns

**Navigation / structure**

- **Subcommand + noun/verb consistency** — e.g. `<tool> task add`, `<tool> task list`, `<tool> task done <id>` (names TBD)—mirrors `**gh`-style** discoverability.
- **“Thin” default help, “thick” leaf help** — top-level = map; subcommand = **examples + file locations** (config, data).

**Interaction**

- **One row, one identity, one action** — same spirit as **issue lists** you act on with a **single obvious next step** (your **checkbox** metaphor).
- **Explicit alternate views** — like **filtered lists** in other CLIs: **default = incomplete**, **other command = completed only** (no hidden mode).

**Presentation (plain text)**

- **Fixed columns** for **dates/times** and **state markers**—**scan-first**, like `**git status`** or `**gh issue list**`.
- **Overdue as a label/marker** always visible—parallel to how serious CLIs **tag** state (`MERGED`, `behind`, etc.), not just color.

### Anti-Patterns to Avoid

- **Errors on stdout** — breaks piping and erodes trust; **stderr-only** for problems.
- **Silent success or silent failure** — especially on **save/load**; users should **never** guess whether data is safe.
- **Overloading one view** — mixing **completed** into **default** “for convenience” **violates** your core mental model and **dilutes** overdue signal.
- **Cryptic flags** — avoid **one-letter** collisions and **inconsistent** negation (`--no-x` vs `--disable-x`) without documentation.
- **Surprise destructive work** — bulk delete / wipe without **confirmation** (your PRD already says **confirm**—keep it).

### Design Inspiration Strategy

**Adopt**

- **Hierarchical help with examples** at the **leaf** commands users run daily (**add**, **list**, **done**, **completed**).
- **PowerShell completion** as a **first-class** adoption channel (as in your PRD).
- **Stable text layout** and **state tags** for **overdue** and **due-soon** if you ever split bands later.

**Adapt**

- **GitHub-style** subcommand depth **without** unnecessary depth—stay **shallow** for MVP (solo tool, not a platform).
- **Kubernetes-style** verbosity flags are **out of scope** unless you add them later; **plain human output** first.

**Avoid**

- **TUI-by-stealth** complexity—rich interaction **without** declaring it would fight your **plain-text MVP**.
- **JSON-first** ergonomics—PRD says **plain text v1**; don’t let **scripting** aesthetics **steal** from **human scan speed**.

## Design System Foundation

### 1.1 Design System Choice

**Choice:** A **project-owned, text-first output system** (“**terminal design system**”) rather than a GUI component library.

Concretely:

- **Layout grammar** — Rules for **columns**, **alignment**, **padding**, and **line wrapping** for task rows (IDs, description, **created**, **complete-by**, **state**).
- **Semantic markers** — Stable **tokens** for states: e.g. `**[OVERDUE]`**, `**[DUE]**` (if you add bands later)—**always** present where the PRD requires **non-color** cues (NFR).
- **Stream semantics** — **stdout** = primary human result; **stderr** = errors, warnings, and **diagnostics**; documented once in help so behavior matches **mainstream CLI** expectations.
- **Optional styling layer** — If color or emphasis is used: **respect** terminal capability and `**NO_COLOR`**; **never** encode meaning in color alone.

This maps to the workflow’s “custom system” idea (full control, no dependency on a web design kit) while staying honest about **plain-text MVP**.

### Rationale for Selection

- **PRD / project-type constraints:** **CLI**, **Windows terminal**, **plain text v1**—a **web** design system would be **the wrong layer** and would not ship in the artifact users see.
- **Consistency without pixels:** A **small set of text tokens** (column order, markers, labels) gives you **the same benefits** as a UI kit: **predictable scanning** and **fewer one-off formats**.
- **Accessibility in-terminal:** **Keyboard-first** is already required; **no color-only** overdue signaling requires **explicit labels/markers** in the **layout system**, not ad hoc strings per command.
- **Speed for solo dev:** One **documented convention** beats reinventing layout per subcommand.

### Implementation Approach

- **Author a short “output spec”** (even if only in this UX doc first): **field order**, **date/time format** (configurable via config file per PRD), **default width** behavior, **truncation** rules for long titles.
- **Centralize formatting** in code (e.g. one **table builder** or **formatter package**) so `**list`**, **completed**, and **errors** don’t drift.
- **Help text** uses the **same vocabulary** as on-screen labels (`OVERDUE`, column headers)—**words match pixels** (text) everywhere.
- **PowerShell completion** and **help** are part of the **system**: **discoverability** is a **designed surface**, not an afterthought.

### Customization Strategy

- **User-level:** **Config file** controls **paths**, **save cadence**, and **display** toggles that affect **format** (e.g. **timestamp format**, **24h vs 12h** if offered)—per PRD precedence (**defaults → config → flags**).
- **Environment:** Honor `**NO_COLOR`** and **terminal width** where reasonable; **degrade** to **unstyled** or **narrow** layouts **without** losing **state labels**.
- **Future:** If you add **JSON** or **TUI** later, treat them as **new output adapters** on top of the **same semantic model**—not a second ad hoc design.

## 2. Core User Experience

### 2.1 Defining Experience

**The one-line story:** *“I open my list, the overdue stuff shouts, I tick one thing off, and the terminal tells me the truth.”*

The **defining experience** is **glanceable triage on the default list**: **only incomplete work**, **overdue visually and semantically obvious**, **created** and **complete-by** visible per row, and a **single clear completion affordance** per task—followed by **immediate**, **honest** feedback (**stdout** / **stderr** / **exit code**).

If that loop works, **add**, **completed review**, **help**, and **config** are supporting cast—not the product’s soul.

### 2.2 User Mental Model

Users bring a **paper checklist** or **sticky-note** mental model:

- **Open items** = what I still owe.
- **Done** = cross it off; it **should not clutter** the working list.
- **Deadline** = when it **burns**—if it’s past, **I should not miss**.

They also bring **CLI literacy**: **subcommands**, **flags**, **help**, and **scripting expectations** from tools like **Git** and `**gh`**. Friction points to avoid: **mixed streams**, **ambiguous state**, **lists that lie** after a crash, and **completion** that feels like **debugging** instead of **checking a box**.

### 2.3 Success Criteria

- **Scan:** In **under five seconds** on the default list, the user can answer: **What’s overdue?** **What’s next?**
- **Act:** From that same view, they can **complete** a task **without** reading a manual for every session.
- **Trust:** After **complete**, **add**, or **save**, the user **knows** whether it worked—**no** guessing, **no** silent failure.
- **Separation:** **Completed** work **never** appears in the default list; **review** is a **deliberate** mood switch.
- **Recovery:** Bad **config** or **load** errors **orient** the user (**stderr**), **do not** masquerade as an **empty** list without explanation.

### 2.4 Novel UX Patterns

**Mostly established, deliberately composed:**

- **Established:** **Subcommand** CLI, **tabular** text, **stdout/stderr** split, **exit codes**, **help + completion**—all **familiar** to the audience.
- **Not novel for novelty’s sake:** The **checkbox** metaphor in a **text list** is **familiar** from apps and **issue trackers**; implementation may be **numeric ID**, **hotkey**, or **TBD**, but the **model** is **teachable in one sentence**.
- **Innovation is in the bundle:** **Incomplete-only default** + **strong overdue** + **separate completed path** + **trustable persistence**—together, **disciplined**, not **experimental**.

**Education strategy:** **Examples in `--help`** and **one** recommended **first-run** path in docs (`add` → `list` → `done` → `completed`).

### 2.5 Experience Mechanics

**1. Initiation**

- User opens a **terminal** and runs the **list** subcommand (exact name TBD)—often **without** thinking, like `git status`.

**2. Interaction**

- **System** shows rows: **stable columns**, **state markers**, **timestamps**.
- **User** completes **one** task via the **per-row affordance** (implementation detail).

**3. Feedback**

- **Success:** Short **confirmation** on **stdout**; **exit 0**; row **disappears** from the default view on next **list**.
- **Failure:** **stderr** message with **what** failed; **non-zero** exit; **no** partial pretend-success.

**4. Completion**

- **User** knows the task **left** the active set; **completed** path is available when they want **closure**, not **during** triage.

## Visual Design Foundation

### Color System

**Context:** Output is **plain text** in a **Windows terminal**; **color is optional** and **must not** be the only overdue signal (PRD / NFR).

**Semantic intent (when ANSI color is enabled and not suppressed):**


| Semantic role           | Typical use                    | Notes                                                                                                    |
| ----------------------- | ------------------------------ | -------------------------------------------------------------------------------------------------------- |
| **Normal / default**    | Body text, column data         | Respect **host theme**; do not fight the user’s terminal theme.                                          |
| **Overdue emphasis**    | Open task past **complete-by** | **Strong** when color is on—**always** paired with `**[OVERDUE]`** (or equivalent label).                |
| **Due soon (optional)** | If you add a band later        | Subtle distinction only if **redundant** text cue exists.                                                |
| **Success feedback**    | Mutation succeeded             | Optional **green** on **stdout** one-liners—keep **short**.                                              |
| **Error / diagnostic**  | Problems, hints                | Prefer **stderr**; often **red** or default stderr styling—**content** must carry meaning without color. |


**Policies**

- `**NO_COLOR`** — If set, **disable** ANSI styling; **labels and layout** remain fully meaningful.
- **TTY detection** — Avoid emitting ANSI when **stdout is not a TTY** (e.g. piping), unless you add an explicit **force-color** flag later.
- **No “pretty only in color”** — Every state users care about has a **text token** (marker, column, word).

### Typography System

**Reality:** The “typeface” is **whatever the terminal uses** (often **Consolas**, **Cascadia Code**, **Segoe UI Mono**, etc.). You **do not** ship a web font.

**Design choices that *are* in scope:**

- **Monospace assumption** — Align **IDs**, **dates**, and **columns** for **scanning**; never rely on proportional width.
- **Character set** — Prefer **ASCII** for **core** markers and table borders; if Unicode is used (e.g. **box-drawing**), document **fallback** behavior on **cmd** vs **PowerShell**.
- **Hierarchy without font size** — Use **column order** (ID left, description flex, dates right), **headers**, **blank lines** between **sections** (e.g. before **errors** in long output), and **ALL-CAPS sparingly** for section titles if needed.

### Spacing & Layout Foundation

**Unit:** Treat **one character cell** as the minimum grid—**column widths** are the spacing system.

**Principles**

- **Density:** **Efficient** by default—this is a **working list**, not a brochure. Prefer **one line per task** where possible.
- **Columns:** Fixed or **min-width** columns for **ID**, **created**, **complete-by**; **description** may **truncate** with **ellipsis** and optional **full text** via another command later (post-MVP unless PRD adds it).
- **Gutters:** **Two spaces** minimum between logical columns (tune to **80**- and **120**-column terminals); **wrap** long descriptions **predictably** (hanging indent under **ID** column if wrapped).
- **Tables:** Optional **header row** + **separator line** (e.g. `---`) for **long** sessions—keep **default** output **compact** if the PRD prioritizes speed.

### Accessibility Considerations

- **Keyboard-only** — All core flows operable **without a mouse** (NFR); **list + complete** must not require **mouse** or **exact cell click** (there is no pointer in plain CLI).
- **Color** — **Never** the sole signal for **overdue**; use **labels** / **markers** / **column** semantics.
- **Contrast** — Defer to **terminal theme**; avoid **low-contrast** gray-on-gray for **critical** state when color is used.
- **Screen readers / narration** — Plain text **linearizes** well; avoid **decorative** Unicode that **reads badly** in narration when a **simple** marker works.
- **Cognitive load** — **Stable column order** and **consistent vocabulary** across **list**, **completed**, and **help** reduce **parse** effort.

## Design Direction Decision

### Design Directions Explored

Six **text-only** list layouts were captured as comparable mockups (see `**ux-design-directions.html`** in the same folder as this spec):


| Code  | Idea                             | Tradeoff                                                 |
| ----- | -------------------------------- | -------------------------------------------------------- |
| **A** | Minimal one-line rows            | Fast, least vertical space; alignment depends on width   |
| **B** | Table + header + separator       | **High scannability**; familiar next to `git` / `gh`     |
| **C** | Status column + `[ ]` hint       | Strong **checkbox** metaphor; slightly wider             |
| **D** | Dense 80-column                  | Good for **split panes**; needs legend for abbreviations |
| **E** | Narrative blocks                 | Nice for **few** tasks; weaker at **many** rows          |
| **F** | TSV-style for pipes / `NO_COLOR` | **Scripting**-friendly; not the primary interactive view |


### Chosen Direction

**Primary (interactive default list):** Combine **B + C** — a **stable table** with **header row** and an explicit `**STATUS`** column using plain words (`**OVERDUE**`, `**OK**` or `**OPEN**`) **plus** a `**[ ]` affordance** column where the PRD’s “checkbox-like” interaction lives.

**Secondary (automation / piping):** Adopt the **spirit of F** — when **stdout is not a TTY** or `**NO_COLOR`** is set, prefer **no ANSI** and optionally **simpler columns** (still **non‑ambiguous** labels), so **piping** and **logs** stay clean.

**Not default for MVP:** **E** as the only layout (poor scale); **D** abbreviations (`**OD!`**) unless we also print a **legend** every time (adds noise).

### Design Rationale

- Matches **emotional goals**: **control** and **trust** come from **predictable columns** and **words**, not decoration.
- Satisfies **NFR**: **overdue** is **labeled** in the **STATUS** column, not **color-only**; optional ANSI can **amplify** `OVERDUE` later without changing meaning.
- Fits **core loop**: **scan → complete** is faster when **ID** and **status** align in **fixed columns** (Directions **B/C**).
- **F** supports **CLI best practice**: **don’t pollute pipes** with escape codes; keep **semantics** in **text**.

### Implementation Approach

- **One formatter module** owns **column widths**, **truncation**, and **headers** so `**list`**, `**completed**`, and **errors** stay consistent with **help** text.
- **MVP:** Ship **one** interactive table style (**B+C**); add **TTY detection** so **piped** output can follow **F**-style automatically (exact rules in implementation).
- **Document** in `**--help`** the **column meanings** and **example** rows (copy-pastable), matching `**ux-design-directions.html`** vocabulary where possible.

## User Journey Flows

PRD journeys define **who** and **why**; these flows define **how** it should feel in the terminal: **few surprises**, **clear streams**, **explicit** completed vs default.

### Journey 1 — Capture → scan → complete (happy path)

**Goal:** Add work, see it in the **incomplete-only** list with **clear times**, **complete** it, and see it **leave** the default surface.

```mermaid
flowchart TD
  A[Open PowerShell / cmd] --> B[Run add: description + complete-by]
  B --> C{Mutation OK?}
  C -->|stderr + non-zero exit| D[Read error; fix input or config]
  D --> B
  C -->|stdout confirmation + exit 0| E[Run default list]
  E --> F[Scan table: STATUS + OVERDUE obvious]
  F --> G[Invoke per-row complete affordance e.g. done id]
  G --> H{Mutation OK?}
  H -->|stderr + non-zero| I[Read error; retry or fix]
  I --> G
  H -->|stdout + exit 0| J[Run default list again optional]
  J --> K[Completed task absent from default view]
```



**Notes:** **Periodic save** may occur in the background; user does not need an extra step for persistence on the happy path.

### Journey 2 — “Important thing is overdue”

**Goal:** User feels vague stress → opens **default list** → **overdue** is **impossible to miss** (STATUS column + marker; optional color does not carry meaning alone).

```mermaid
flowchart TD
  A[Feel vague worry] --> B[Run default list]
  B --> C{Any row STATUS = OVERDUE?}
  C -->|no| D[Reassurance or reprioritize not in scope here]
  C -->|yes| E[Visually anchored row: ID + times + label]
  E --> F{User action}
  F -->|Mark done| G[done flow as Journey 1]
  F -->|Defer| H[Leave list; trust remains]
```



### Journey 3 — Day review (completed only)

**Goal:** **Closure** without polluting the **work** list—user runs the **dedicated completed** command or option.

```mermaid
flowchart TD
  A[End of day] --> B[Run completed-only command]
  B --> C{OK?}
  C -->|stderr + non-zero| D[Error: explain; fix path or store]
  D --> B
  C -->|stdout table + exit 0| E[Read finished tasks + timestamps]
  E --> F[Mental closure without mixing into default list]
```



### Journey 4 — Trust break / recovery

**Goal:** Crash, bad file, or bad config → user gets **orientation**, not **silent loss**.

```mermaid
flowchart TD
  A[Any command] --> B{Load / save / config OK?}
  B -->|failure| C[stderr: clear problem + hint]
  C --> D[non-zero exit]
  D --> E{Destructive op requested?}
  E -->|yes bulk risk| F[Confirm prompt unless non-interactive policy defined]
  F --> G[User accepts or aborts]
  B -->|success| H[Normal stdout behavior]
  E -->|no| H
```



### Journey Patterns

- **Entry:** Almost every session starts with `**list`** (default) or `**add**`—optimize **help** and **completion** for those verbs.
- **Feedback:** **Mutations** always end in **explicit** success/failure; **list** is **read-only** except where interactive completion is defined.
- **Separation:** **Default path** = incomplete; **branch** = completed view—**no** hidden toggle on the default command for MVP.
- **Recovery:** **Errors** point to **config path**, **data path**, or **next command** in **help**, not just codes.

### Flow Optimization Principles

1. **Minimize steps to first value** — `add` → `list` should work with **examples** from `--help` alone.
2. **One mental model for tables** — **Same columns** (where applicable) for default and completed views; change **filter**, not **vocabulary**.
3. **Cognitive quiet** — Avoid **extra prompts** except **destructive** or **ambiguous** recovery cases defined in the PRD.
4. **Pipe-safe** — When not a TTY, prefer **F-style** output (Design Direction Decision) so scripts do not inherit **surprises**.

## Component Strategy

### Design System Components

From the **text-first / terminal** foundation (not a GUI kit), these are the **reusable primitives** every feature should compose from:


| Primitive               | Role                                                                                                                          |
| ----------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| **Stream router**       | Sends **normal output** to **stdout**, **errors/diagnostics** to **stderr**; sets **exit code** consistently.                 |
| **Table formatter**     | Shared column widths, headers, truncation, wrapping rules for **default** and **completed** lists (Design Direction **B+C**). |
| **TTY / style gate**    | Suppresses ANSI when **not a TTY** or `**NO_COLOR`**; optional **F-style** simplified columns for pipes.                      |
| **Help surface**        | Structured **usage**, **flags**, **examples**, **config/data paths**—same vocabulary as on-screen labels.                     |
| **Completion metadata** | Source for **PowerShell** tab completion (subcommands + key flags).                                                           |


These are **foundation components** in code terms: **one implementation**, many commands.

### Custom Components

**1. Task row (interactive list)**

- **Purpose:** One **incomplete** task as a **scannable** line with **ID**, **STATUS** (`OVERDUE` / `OPEN`), `**[ ]`**, **created**, **complete-by**, **summary**.
- **Content:** Fields from PRD; **truncation** with documented rules.
- **Actions:** **Complete** via separate command referencing **ID** (or future interactive picker—implementation detail).
- **States:** `OPEN`, `OVERDUE` (incomplete only in default list).
- **Accessibility:** **Keyboard-only**; **labels** never **color-only**; stable column order.

**2. Mutation result line**

- **Purpose:** After **add** / **done** / destructive ops, a **single** clear **stdout** line (or structured multi-line only if needed), plus **exit 0**.
- **States:** success vs failure (**stderr** for failure).

**3. Destructive confirmation prompt**

- **Purpose:** **Bulk** or **wipe** operations per PRD—**confirm** before irreversible harm.
- **States:** interactive **yes/no**; non-interactive policy **defined** in implementation (fail closed or require `--force`—document in help).

**4. Error block**

- **Purpose:** **stderr** template: **what failed**, **which file/path**, **suggested next step** (e.g. `todo help config`).
- **States:** config invalid, IO error, corrupt store, locked file.

**5. (Optional) Save / integrity indicator**

- **Purpose:** If you surface **autosave** in UX at all, keep it **subtle** (or **only** on failure)—avoid **noisy** banners every N seconds.

### Component Implementation Strategy

- **Single formatter package** owns **tables** and **row rendering**; commands stay **thin**.
- **Shared types** for **task** and **list view model** so **tests** hit the same shapes as **CLI output**.
- **Help** and **completion** generated or **verified** against the **same** command registry to avoid **drift**.

### Implementation Roadmap

**Phase 1 — MVP-critical**

1. **Stream router** + **error block** (trust path).
2. **Table formatter** + **task row** (default + completed filters).
3. **Mutation result line** for **add** and **done**.
4. **Help surface** + **completion** stubs for **core** verbs.

**Phase 2 — Trust & safety**

1. **Destructive confirmation** + documented **non-interactive** behavior.
2. **TTY / style gate** + **pipe** layout (**F-style**).

**Phase 3 — Polish (post-MVP if not required earlier)**

1. Optional **integrity** messaging, richer **recovery** hints, extra **flags** only if they stay **subordinate** to plain-text clarity.

## UX Consistency Patterns

### Button Hierarchy

**CLI translation: command & flag priority**


| Priority        | Meaning                   | Examples (names TBD)                                                                  |
| --------------- | ------------------------- | ------------------------------------------------------------------------------------- |
| **Primary**     | What users do every day   | **list** (default incomplete), **add**, **done**                                      |
| **Secondary**   | Regular but less frequent | **completed** view, **config** path display                                           |
| **Destructive** | Irreversible or bulk loss | **clear**, **purge**, bulk delete—always **confirm** or **explicit force** per policy |


**Rules**

- **Help** and **completion** surface **primary** verbs first.
- **Destructive** commands **never** read as “primary” in help ordering or **examples**.

### Feedback Patterns

**Streams and tone**


| Situation                           | Where      | Style                                                                        |
| ----------------------------------- | ---------- | ---------------------------------------------------------------------------- |
| **Success (mutation)**              | **stdout** | Short, past tense: `Marked task 3 done.`                                     |
| **Success (read-only)**             | **stdout** | Table or empty state—**no** fake cheerleading                                |
| **User error** (bad flag, bad date) | **stderr** | **What** + **fix**: `unknown flag --foo`; suggest `todo list --help`         |
| **System error** (IO, corrupt file) | **stderr** | **What** + **path** + **next step** (see Component Strategy **error block**) |
| **Warning** (optional)              | **stderr** | Sparingly; do not **pollute** stdout used for piping                         |


**Exit codes:** **0** on success; **non-zero** on any user-visible failure—consistent with **Flow Optimization** principles.

### Form Patterns

**CLI translation: arguments & flags**

- **Required** inputs are **positional** or **required flags**—document clearly in **help** and **examples**.
- **Validation** fails **before** side effects: **stderr** + **non-zero**; **no** partial writes.
- **Date/time** formats: **one** documented default in help; **config** may override display, not **silently** change semantics.
- **Idempotency:** Where it matters (e.g. **done** on unknown ID), define **one** clear behavior and **document** it.

### Navigation Patterns

**CLI translation: structure & discovery**

- **Subcommands** mirror **mental model**: `task`-scoped vs top-level—choose **one** scheme and **stick** to it.
- **Global help** lists **verbs** + **one-line** purpose; **leaf help** has **examples** and **file paths**.
- **PowerShell completion** tracks the **same** tree as help—no **hidden** commands.

### Additional Patterns

**Empty states**

- **Default list empty:** **stdout** message: no tasks, suggest `**add`** with example—**not** an error.
- **Completed list empty:** Neutral, not judgmental.

**“Loading”**

- **Interactive:** Prefer **instant** return for MVP; long operations **not** in scope—if added later, **spinner** on **stderr** only, never corrupt **stdout** pipes.

**Search / filter**

- **Post-MVP** unless PRD adds; if added, **consistent** flags (`--status`, `--overdue-only`) and **same** table formatter.

**Confirmations**

- **Destructive:** **y/N** default **safe**; **stdin** non-interactive → **fail** or `**--force`** per documented policy.

## Responsive Design & Accessibility

### Responsive Strategy

**Product surface:** **Windows terminal** (PowerShell primary; cmd possible). There is **no** separate mobile/tablet/desktop **GUI**—**“responsive” = layout adaptation to terminal geometry and piping.**


| Context                        | Strategy                                                                                            |
| ------------------------------ | --------------------------------------------------------------------------------------------------- |
| **Wide terminal** (~120+ cols) | Prefer **full table** (Design Direction **B+C**): readable **columns**, minimal truncation.         |
| **Standard** (~80 cols)        | **Truncate** long titles with **ellipsis**; optional `**--full` / config** later for wrap behavior. |
| **Narrow / split panes**       | Same formatter, **tighter** columns or **more** truncation; **never** drop **STATUS** or **ID**.    |
| **Stdout not a TTY (pipe)**    | **F-style** simplified columns; **no ANSI**; stable for **scripts** (Design Direction Decision).    |


**Principles**

- **Degrade gracefully:** Shrink **description** column before **losing** **ID**, **dates**, or **OVERDUE** label.
- **Document** wrapping/truncation rules in **help** so behavior is **predictable**.

### Breakpoint Strategy

Use **character-width bands** instead of CSS pixels:


| Band         | Approx cols | Behavior                                                                                                                          |
| ------------ | ----------- | --------------------------------------------------------------------------------------------------------------------------------- |
| **Comfort**  | ≥ 100       | Default column widths; optional **separator** row under header.                                                                   |
| **Standard** | 80–99       | Slightly **narrower** gutters; truncate earlier.                                                                                  |
| **Tight**    | < 80        | **Maximum** truncation; still **one line per task** when possible; document **minimum** supported width in README/help if needed. |


**“Mobile-first”** does not apply as in web design; **default** implementation targets **80 cols** as a **common floor**, then **expand** when `COLUMNS` (or equivalent) allows.

### Accessibility Strategy

**Target:** Meet **PRD/NFR** and **CLI-appropriate** inclusive design—not a blanket **WCAG 2.x** web audit (no DOM). Use **WCAG-style** thinking where it applies (**perceivable** state, **operable** without pointer).


| Area                           | Requirement                                                                                                                                                    |
| ------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Keyboard**                   | **All core flows** without mouse (NFR-A1): **invoke** via shell; **complete** via command + **ID** (or documented interactive mode).                           |
| **Color**                      | **Never** sole signal for **overdue** (NFR-A2 + Visual Foundation): **STATUS** text / markers always present.                                                  |
| **Contrast**                   | When using ANSI, avoid **low-contrast** **gray-on-gray** for **critical** states; respect `**NO_COLOR`**.                                                      |
| **Screen readers / narration** | **Linear** plain text is inherently friendly; prefer **readable** labels (`OVERDUE` not **only** symbols); avoid **decorative** Unicode that **reads poorly**. |
| **Cognitive load**             | **Stable** vocabulary across **help**, **list**, **errors** (UX Consistency Patterns).                                                                         |


**Compliance framing:** Aim for **“keyboard + non-color state + clear errors”** as the **MVP accessibility bar**; revisit **formal** standards if you add a **web UI** or **TUI** later.

### Testing Strategy

**Terminal layout**

- **Manual:** **PowerShell** at **80**, **100**, **120** cols; **Windows Terminal** and **legacy** host if feasible.
- **Scripted:** Golden **stdout** snapshots for **list** at fixed **width env** (where stable in CI).

**Pipes / automation**

- Assert **no ANSI** in **piped** output when policy says so; **stable** columns for **grep**/**findstr** workflows.

**Accessibility**

- **Keyboard-only** walkthrough of **add → list → done → completed** (no mouse).
- **NO_COLOR** run: **overdue** still obvious from **text**.
- Optional: **Narrator** spot-check on **representative** output (how **task rows** are read).

### Implementation Guidelines

- Read `**COLUMNS`** / **console width** when available; **sensible default** when not (e.g. **80**).
- **Centralize** width logic in **table formatter** (Component Strategy)—commands **do not** hand-roll spacing.
- **stderr** for **all** user-relevant failures; **document** **exit codes** in **help** where stable.
- **Avoid** embedding **escape sequences** in **strings** scattered across the codebase—**one** style module.

