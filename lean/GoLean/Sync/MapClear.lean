namespace GoLean.Sync

/-- Go 1.27.0 sync/map.go:55–59 and internal/sync/hashtriemap.go:521–527.
Replacing the trie root with an empty node removes every sequential binding. -/
def mapClear (_entries : List (κ × υ)) : List (κ × υ) :=
  []

theorem mapClear_empty (entries : List (κ × υ)) : mapClear entries = [] := rfl

end GoLean.Sync
