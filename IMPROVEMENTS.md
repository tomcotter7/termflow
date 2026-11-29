1. **Add Tests** - No tests visible. At minimum, add tests for `formatTasks()`, `priorityOrdering()`, and storage operations.
2. **Use Interfaces for Storage** - `Handler` could implement an interface for easier testing/mocking.

## ✨ Feature Improvements

4. **CLI Access** - Allow for adding/promoting/editing tasks/notes directly from the CLI for agents.
5. **Smart Defaults** - New tasks default to "today" priority if added in morning, "tomorrow" if added after 6pm
6. **Time Tracking Light** - Simple start/stop timer per task, no complexity
7. **Confirm Destructive Actions** - "Delete task? (y/n)" for delete operations

*Which of these is the best?* I would be worried about making super small tasks just to hit the counter/sumarry

11. **Frictionless Capture** - Biggest real blocker: the add form has 6 fields, so adding a task *feels* like paperwork and tasks don't get entered.
12. **Mode Stack** - Keep a stack of previous modes so `Esc` always goes back to the mode you came from. Today `model.prevMode` holds only one mode, and some modes hard-code their exit (e.g. `Esc` in the add-note form always goes to `CommandMode`, even when opened with `n` from the board).

8. **Weekly Summary** - Optional: "You completed 12 tasks this week" on Monday
9. **Streak Counter** - Days in a row with at least one completed task
10. **Velocity Hint** - Subtle indicator if you're completing more/fewer tasks than usual

## 🐛 Minor Issues

- The `showModetitleStyle` uses deprecated `.Copy()` - use `.Inherit()` or just create new styles
- `trimToLength()` in `showmode.go` is defined but never used
- Consider using `crypto/rand` with proper error handling or switch to `math/rand/v2` for non-crypto IDs

