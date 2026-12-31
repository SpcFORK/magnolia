# Retained UI row layout and mirror cleanup

Row layout now declares its own coordinate and step locals before use. The
previous row branch assigned to names that only existed in the separate column
branch; a centered two-child row failed with `cy is undefined` on the native
engine. `ui_row_mirror_cleanup` checks the resulting coordinates and a subtree
cleanup.

Destroying a retained UI subtree now deletes its mirror records rather than
replacing them with null. In the focused 32-cycle test the old code left 65
mirror keys despite an empty root; the new code leaves only the root key. This
reduces retained metadata, not a guarantee that resources or all allocations
are reclaimed. Stale node and subtree semantics continue to use the existing
core implementation.

Both fixtures passed native, bytecode, JavaScript and generated Go. The
standalone cleanup fixture also passed generated C. A later C builtin-value fix
removed the row fixture's original null-call error, but its C output still has
missing coordinates (`[:list, ?, ?, ?, ?, 1, 0]` instead of
`[:list, 4, 6, 52, 6, 1, 0]`). That case remains a known divergence, not a
pass. The existing 60 `ui-surface` tests
passed in both native and bytecode; broader backend correctness is not implied.
