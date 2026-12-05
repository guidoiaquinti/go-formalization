import GoLean.Go.Types.ObjectID
import Init.Data.List.Find

namespace GoLean.Go.Types.NamedLookupMethod

open GoLean.Go.Types.ObjectID

def nameMatches (fold : Bool) (name candidate : Bytes) : Bool :=
  if fold then GoLean.Strings.equalFold candidate name else candidate == name

/-- Look up a declaration position on the origin, then read the result at
    that position on the receiver (which may be an instance). -/
def lookup (owner request : PackagePath) (name : Bytes) (fold : Bool)
    (origin : List Bytes) (receiverMethod : Nat → Nat) : Option (Nat × Nat) :=
  if name == [95] || !(samePkg owner request || isExported name || fold) then none
  else (origin.findIdx? (nameMatches fold name)).map fun i => (i, receiverMethod i)

theorem blank (owner request : PackagePath) (fold : Bool)
    (origin : List Bytes) (receiverMethod : Nat → Nat) :
    lookup owner request [95] fold origin receiverMethod = none := by simp [lookup]

theorem inaccessible (owner request : PackagePath) (name : Bytes)
    (origin : List Bytes) (receiverMethod : Nat → Nat)
    (different : samePkg owner request = false) (unexported : isExported name = false) :
    lookup owner request name false origin receiverMethod = none := by
  simp [lookup, different, unexported]

def matching (fold : Bool) (name candidate : Bytes) : Bool :=
  (fold && GoLean.Strings.equalFold candidate name) || (!fold && candidate == name)

private theorem nameMatches_spec (fold : Bool) (name candidate : Bytes) :
    nameMatches fold name candidate = matching fold name candidate := by
  cases fold <;> simp [nameMatches, matching]

theorem selected (owner request : PackagePath) (name : Bytes) (fold : Bool)
    (origin : List Bytes) (receiverMethod : Nat → Nat) (i method : Nat)
    (nonblank : name ≠ [95]) (accessible : samePkg owner request || isExported name || fold) :
    lookup owner request name fold origin receiverMethod = some (i, method) ↔
      method = receiverMethod i ∧
      ∃ h : i < origin.length, matching fold name origin[i] ∧
        ∀ j (earlier : j < i), ¬ matching fold name (origin[j]'(Nat.lt_trans earlier h)) := by
  have found := @List.findIdx?_eq_some_iff_getElem Bytes origin (matching fold name) i
  have compare : nameMatches fold name = matching fold name := funext (nameMatches_spec fold name)
  simp [lookup, nonblank, accessible, compare, Option.map_eq_some_iff]
  constructor
  · intro ⟨index, matchAt, hi, hm⟩
    subst index
    exact ⟨hm.symm, by simpa using found.mp matchAt⟩
  · intro ⟨hm, evidence⟩
    exact ⟨i, found.mpr (by simpa using evidence), rfl, hm.symm⟩

end GoLean.Go.Types.NamedLookupMethod
