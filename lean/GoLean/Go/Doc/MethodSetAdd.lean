import GoLean.Go.Doc.MethodSetSet

namespace GoLean.Go.Doc

structure AddMethod where
  identity : Nat
  method : MethodEntry
  examples : Option Nat

abbrev AddMethods := List Nat → Option (Option AddMethod)

/-- Go 1.27.0, src/go/doc/reader.go:105–118. The successful result describes
an update at the argument's key, with none representing no write. The
supplied fresh identity represents allocation of a conflict entry. -/
def methodSetAdd (methods : Option AddMethods) (incoming : Option AddMethod) (fresh : Nat) :
    Except Unit (Option (List Nat × AddMethod)) :=
  match incoming with
  | none => .error ()
  | some incoming =>
    match methods with
    | none => .error ()
    | some methods =>
      let key := incoming.method.name
      let level := incoming.method.level
      let old := (methods key).join
      if old.all (fun entry => level < entry.method.level) then
        .ok (some (key, incoming))
      else if old.any (fun entry => level == entry.method.level) then
        .ok (some (key, ⟨fresh, ⟨[], key, 0, [], [], level⟩, none⟩))
      else .ok none

theorem methodSetAdd_spec (methods : AddMethods) (incoming : AddMethod) (fresh : Nat) :
    methodSetAdd (some methods) (some incoming) fresh =
      match (methods incoming.method.name).join with
      | none => .ok (some (incoming.method.name, incoming))
      | some old =>
        match compare incoming.method.level old.method.level with
        | .lt => .ok (some (incoming.method.name, incoming))
        | .eq => .ok (some (incoming.method.name,
          ⟨fresh, ⟨[], incoming.method.name, 0, [], [], incoming.method.level⟩, none⟩))
        | .gt => .ok none := by
  cases h : (methods incoming.method.name).join with
  | none => simp [methodSetAdd, h]
  | some old =>
    by_cases lower : incoming.method.level < old.method.level
    · simp [methodSetAdd, h, Int.compare_eq_ite_lt, lower]
    · by_cases higher : old.method.level < incoming.method.level
      · have different : incoming.method.level ≠ old.method.level := by omega
        simp [methodSetAdd, h, Int.compare_eq_ite_lt, lower, higher, different]
      · have equal : incoming.method.level = old.method.level := by omega
        simp [methodSetAdd, h, equal]

theorem methodSetAdd_panic (methods : Option AddMethods) (incoming : Option AddMethod)
    (fresh : Nat) (invalid : methods = none ∨ incoming = none) :
    methodSetAdd methods incoming fresh = .error () := by
  rcases invalid with hm | hi
  · subst methods
    cases incoming <;> rfl
  · simp [methodSetAdd, hi]

end GoLean.Go.Doc
