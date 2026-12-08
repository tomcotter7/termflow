1. **Add Tests** - No tests visible. At minimum, add tests for `formatTasks()`, `priorityOrdering()`, and storage operations.
2. **Use Interfaces for Storage** - `Handler` could implement an interface for easier testing/mocking.

## ✨ Feature Improvements

7. **Confirm Destructive Actions** - "Delete task? (y/n)" for delete operations

12. **Mode Stack** - Keep a stack of previous modes so `Esc` always goes back to the mode you came from. Today `model.prevMode` holds only one mode, and some modes hard-code their exit (e.g. `Esc` in the add-note form always goes to `CommandMode`, even when opened with `n` from the board).
13. **Notes as the Backlog** - `enter` on a note promotes it to a task and deletes the note. Today `enter` opens the task form with the note text, but the note stays. To decide: does `esc` in the task form keep the note, how does `submitTaskForm` know which note to delete, and what happens if the task saves but the note delete fails?

8. **Weekly Summary** - Optional: "You completed 12 tasks this week" on Monday
9. **Streak Counter** - Days in a row with at least one completed task
10. **Velocity Hint** - Subtle indicator if you're completing more/fewer tasks than usual

## 🐛 Minor Issues

- The `showModetitleStyle` uses deprecated `.Copy()` - use `.Inherit()` or just create new styles
- Consider using `crypto/rand` with proper error handling or switch to `math/rand/v2` for non-crypto IDs

