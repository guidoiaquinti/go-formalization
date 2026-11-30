namespace GoLean.Crypto.Internal.FipsCache

abbrev Entries := Array (Option Nat)

structure GetResult where
  entries : Entries
  value : Nat := 0
  status : String := "ok"
  checked : Option Nat := none
  calledNew : Bool := false
  deriving DecidableEq

inductive Check where
  | reject | accept | throws
  deriving DecidableEq

inductive NewValue where
  | success (value : Nat)
  | failure
  | throws
  deriving DecidableEq

/-- Go 1.27.0 crypto/internal/fips140cache/cache.go:32–48.
   Each slot names a live weak-pointer key. Slot zero stands for the nil
   pointer. GC scheduling is represented only through direct eviction. -/
def get (entries : Entries) (key : Nat) (check : Check) (newValue : NewValue) : GetResult :=
  let cached := entries[key]?.join
  let create (checked : Option Nat) : GetResult :=
    match newValue with
    | .failure => ⟨entries, 0, "error", checked, true⟩
    | .throws => ⟨entries, 0, "panic:new", checked, true⟩
    | .success value =>
      let updated := entries.set! key (some value)
      if key == 0 && cached.isNone then ⟨updated, 0, "panic:cleanup", checked, true⟩
      else ⟨updated, value, "ok", checked, true⟩
  match cached with
  | none => create none
  | some value =>
    match check with
    | .accept => ⟨entries, value, "ok", some value, false⟩
    | .reject => create (some value)
    | .throws => ⟨entries, 0, "panic:check", some value, false⟩

/-- Go 1.27.0 crypto/internal/fips140cache/cache.go:50–52. -/
def evict (entries : Entries) (key : Nat) : Entries := entries.set! key none

theorem get_accepted (entries : Entries) (key value : Nat) (newValue : NewValue)
    (hit : entries[key]?.join = some value) :
    get entries key .accept newValue = ⟨entries, value, "ok", some value, false⟩ := by
  simp [get, hit]

theorem evict_preservesOther (x y z w : Option Nat) :
    evict #[x, y, z, w] 1 = #[x, none, z, w] := rfl

end GoLean.Crypto.Internal.FipsCache
