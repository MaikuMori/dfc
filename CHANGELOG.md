# Changelog

All notable changes to dfc are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Release notes are managed via [changie](https://changie.dev). Add an entry with `changie new` rather than editing this file by hand; the file is regenerated on release.


## [v0.8.0] - 2026-12-27

### Added

- Expanded tasks show local images; rows with an image are marked ▣

### Changed

- Links in expanded tasks show as clickable text, without the raw URL on terminals with Kitty graphics

### Fixed

- Captured text that starts with a markdown heading keeps only the heading text as its description
- Expanded tasks dim done sub-tasks in full, inline code and links included
## [v0.7.0] - 2026-11-26

### Added

- TUI reopens an unsent capture or edit after the terminal is closed or killed
- TUI resumes where it left off after a terminal restart on terminals that support the [Program Resume Protocol (OSC 7577)](https://www.superlogical.com/rex/docs/build/program-resume)

### Fixed

- Zsh completion works when installed as a file on $fpath
## [v0.6.0] - 2026-10-31

### Added

- Hint when a directory's project is empty but another of its project identities still has tasks
- TUI marks open tasks captured since you last left a project as unread; R marks all read

### Fixed

- Keep a details line placed directly under a task's heading
## [v0.5.1] - 2026-08-02

### Fixed

- `dfc --version` reports the module version when installed via `go install`, and the git revision for source builds.
## [v0.5.0] - 2026-07-24

### Added

- TUI sets the terminal window title to the current project name.

### Fixed

- Marking a task done collapses it if it was expanded.
## [v0.4.0] - 2026-06-30

### Added

- TUI: press 'm' to move the cursor task to another project.
- CLI: `dfc mv <id> <project>` (alias `move`) moves a task to another project.
- CLI: `dfc projects rename`, `set-prefix`, and `merge` manage projects from the command line.
- CLI: `dfc tags rename <old> <new>` renames a tag across every project (with --merge for conflicts).
- CLI: `dfc count [--format prompt|json]` reports open/done task counts for shell-prompt and tmux integration.
- Tasks with `- [ ]` checklists show a `[done/total]` progress badge after the title; the expanded view dims completed items.
- Filter tasks by tag: `#tag` keeps tasks carrying it, `-#tag` drops them, combinable with text. A task's tags are its inline `#tags` plus its project tags.
- Inline #tags render as colored pills: collected after the task title in the list (up to 3, then `+N`) and inline in the expanded view. Forms: `#tag`, `#multi word#`, nested `#a/b`, with `\#` to escape.
- Saved searches: `dfc searches save/list/rm`, expanded by `dfc s @name` / `dfc ss @name` and the TUI `S` picker. Stored in `~/.dfc/searches.json`.
- The TUI filter footer shows syntax help and a live plain-English reading of the query (`showing: tagged #p3, not #later, matching "mig"`).
- Manage saved searches in the TUI: `^s` in the filter saves the current query under a name; the `S` picker renames (`^r`) and deletes (`^⇧d`) them.

### Changed

- The TUI has one filter (`/`) in both views; the global-only tag-filter picker (`f`) is gone — filter by `#tag` instead (project tags are matched too).
- Saved-search names may be free text (spaces allowed); `@name` takes the whole remainder, e.g. `dfc ss "@my tasks"`.
- A filtered list styles done tasks the same muted way as the full list (the search-only flattened styling is gone).

### Fixed

- Search no longer errors on hyphenated terms like `oauth2-proxy`
## [v0.3.0] - 2026-05-31

### Added

- TUI: y yanks the task ULID and Y yanks the markdown path to the system clipboard.

### Fixed

- TUI and inline capture now treat the numpad Enter key the same as the main Enter key.
- Undo restores a soft-deleted project instead of failing.
- The project registry is saved atomically, so a crash can't truncate projects.json.
- Two captures in the same second with the same description keep separate files instead of one overwriting the other.
- Editing a task's description no longer overwrites another task that already owns the target filename.
- The tag-filter picker no longer re-reads every project from disk on each keystroke.
- Undo restores the most recently deleted item when several were deleted in the same second.
- Deleting a task or project can no longer strand or lose it if interrupted mid-delete.
- Searching in global view with an active tag filter now restricts results to the filtered projects.
- Search result highlighting handles accented and non-ASCII words correctly instead of garbling them.
- A corrupt task file no longer hides the rest of its project, and task edits are saved atomically.
- Deleting a task file outside dfc now drops it from search results instead of leaving a dead hit.
- Searches containing a colon, a bare wildcard, or an uppercase AND/OR/NOT no longer fail with a raw database error.
- Looking up a task by its lowercase ULID now finds it.
- A failed project deletion no longer drops the project's tasks from search.
- In global view, esc clears an active tag filter instead of quitting.
- The tag-edit and tag-filter pickers now size to the terminal width.
- Project prefixes with emoji or wide characters align correctly and no longer truncate mid-character in global view.
- `--version` works after a subcommand (e.g. `dfc search --version`), not just as the first argument.
- Restoring an item from trash always clears its entry, even if directory cleanup fails.
- Search reflects an external edit made in the same second as the most recent indexed change.
- Restoring a deleted project from trash restores its custom prefix and tags, not just its name.
## [v0.2.0] - 2026-05-22

### Added

- Tab completion: project slugs and display names after -p/--project, task ULIDs for done/reopen/edit/rm/show, and trash entry IDs for trash restore. zsh and fish menus show the task description next to each ULID.
- --all-projects / -a flag on done, reopen, edit, rm, and show to look up a ULID across every project.
- -p/--project accepts a project's display name (case-insensitive) in addition to its slug.
- TUI: 's' cycles the list sort between modified (file mtime) and created (frontmatter timestamp). Session-only; resets to modified on next launch. 'dfc ls' and 'dfc s/ss' grow a '--sort modified|created' flag (search also keeps the existing 'score' default).
- 'dfc tags' manages project tags. Subcommands: show / add / rm / set / ls. Default target is the cwd-resolved project; '--project/-p' overrides. Tag args accept comma-separated or repeated values.
- '--tag' filter on 'dfc ls -a', 'dfc s', 'dfc ss', 'dfc projects'. Repeatable or comma-separated, OR semantics; '(untagged)' matches projects with no tags.
- TUI: 'f' opens a multi-select tag filter in global view (header count updates live, selection is session-only). 'P → ctrl+t' opens a multi-select tag editor; 'ctrl+n' adds a new tag, 'ctrl+l' clears. Returns to the project switcher on save/cancel.

### Changed

- done, reopen, edit, rm, and show default to looking up the ULID in the cwd-resolved project. Off-project IDs error with a hint to pass --all-projects.
- Project display names and the per-project 'prefix' label are unique. Renames or prefix changes that would collide are rejected; auto-derived names fall back to the slug on collision.
- Per-project display label is named 'prefix' (renamed from 'tag'); JSON key 'prefix', TUI editor 'ctrl+p'.

### Fixed

- Shell completion now follows subcommand aliases (c, s, list), so 'dfc c -p <TAB>' suggests projects the same way 'dfc capture -p <TAB>' does.
- Marking a task done (or open) in the TUI no longer yanks the cursor to follow the task. The cursor holds its on-screen position so rapid space-toggling drains the next task under it.
- Agent skill (skill/SKILL.md): corrected the 'dfc edit' flag docs — '-d' is the short form of '--details' (not '--description'). Added explicit guidance steering agents toward direct markdown file edits for partial changes; 'dfc edit --details' replaces the whole body.
- 'dfc cc' picker and the inline prompt (used by 'dfc c' with no description) now resize to fit the terminal. They previously sat at 40 columns regardless of window width.
- 'changie next auto' caps bumps at minor while the project is pre-1.0; Changed and Removed entries no longer promote the version past v0.x.
- TUI: closing a picker no longer leaves the task list with a single row stranded at the top; the viewport offset is clamped to content.
- TUI: the picker textinput placeholder reflects the open sub-mode ('name', 'prefix', 'new tag') and resets to 'filter' on exit.
## [v0.1.0] - 2026-05-20

### Added

- Initial version