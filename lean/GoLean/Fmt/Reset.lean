namespace GoLean.Fmt

/-- Buffer identities distinguish nil, the old buffer and a distinct replacement.
The flag mask contains all nine fields of Go's fmtFlags. -/
structure ResetState where
  buffer : Nat
  flags : Nat
  width : Int
  precision : Int
  scratch : List Nat

/-- Go 1.27.0 fmt/format.go:54–58. -/
def clearflags (state : ResetState) : ResetState :=
  { state with flags := 0, width := 0, precision := 0 }

/-- Go 1.27.0 fmt/format.go:60–63. -/
def init (state : ResetState) (buffer : Nat) : ResetState :=
  clearflags { state with buffer := buffer }

theorem clearflags_preserves_storage (state : ResetState) :
    (clearflags state).buffer = state.buffer ∧ (clearflags state).scratch = state.scratch :=
  ⟨rfl, rfl⟩

theorem init_rebinds (state : ResetState) (buffer : Nat) :
    (init state buffer).buffer = buffer ∧ (init state buffer).scratch = state.scratch :=
  ⟨rfl, rfl⟩

end GoLean.Fmt
