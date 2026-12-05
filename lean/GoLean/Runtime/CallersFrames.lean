namespace GoLean.Runtime.CallersFrames

/-- Resolved frame labels and a raw PC cursor.
Go 1.27.0 src/runtime/symtab.go:80–195. Missing resolutions are skipped
when cgo symbolization is unavailable. Inline frames in scope already
have their virtual PCs represented explicitly by the caller. -/
structure Cursor where
  remaining : List (Option String)

def callersFrames (pcs : List (Option String)) : Cursor := ⟨pcs⟩

def takeFrame : List (Option String) → Option String × List (Option String)
  | [] => (none, [])
  | none :: rest => takeFrame rest
  | some frame :: rest => (some frame, rest)

def next (cursor : Cursor) : Option String × Bool × Cursor :=
  let (frame, remaining) := takeFrame cursor.remaining
  (frame, (takeFrame remaining).1.isSome, ⟨remaining⟩)

theorem callersFrames_preserves (pcs : List (Option String)) :
    (callersFrames pcs).remaining = pcs := rfl

theorem next_single (name : String) :
    next (callersFrames [some name]) = (some name, false, callersFrames []) := rfl

theorem next_exhausted :
    next (callersFrames []) = (none, false, callersFrames []) := rfl

end GoLean.Runtime.CallersFrames
