// Package format owns user-visible rendering for the CLI: timestamps in IST (Asia/Kolkata),
// default list
// ([RenderDefaultList]) and completed-only list ([RenderCompletedList]), TTY / NO_COLOR
// layout selection ([UseInteractiveListLayout]), and per-view affordance columns
// (default: [ ] todo done <id>; completed: [x]) per Stories 3.4 / 4.1.
// List/completed views must reuse [FormatDisplayTime] for CREATED and DUE so output
// stays aligned with mutation lines from add/done.
package format
