import GoLean.Sort.SearchStrings

namespace GoLean.Reflect.TypeMethodByName

inductive Descriptor where
  | interface (lookup : List UInt8 → Option Nat)
  | concrete (exported : Option (List (List UInt8))) (methodIdentity : Nat → Nat)

/-- Go 1.27.0, src/reflect/type.go:678–708. Interfaces delegate lookup.
Concrete types lower-bound search their ordered exported name table,
then require exact name equality before requesting indexed metadata. -/
def typeMethodByName (descriptor : Descriptor) (name : List UInt8) : Option Nat :=
  match descriptor with
  | .interface lookup => lookup name
  | .concrete none _ => none
  | .concrete (some exported) methodIdentity =>
    let index := GoLean.Sort.searchStrings exported name
    match exported[index]? with
    | some found => if found == name then some (methodIdentity index) else none
    | none => none

theorem typeMethodByName_interface (lookup : List UInt8 → Option Nat) (name : List UInt8) :
    typeMethodByName (.interface lookup) name = lookup name := rfl

theorem typeMethodByName_absent (methodIdentity : Nat → Nat) (name : List UInt8) :
    typeMethodByName (.concrete none methodIdentity) name = none := rfl

theorem typeMethodByName_partition (exported : List (List UInt8)) (methodIdentity : Nat → Nat)
    (name : List UInt8) (cut : Nat) (bounded : cut ≤ exported.length)
    (partition : ∀ i < exported.length, (¬exported[i]?.getD [] < name) ↔ cut ≤ i) :
    typeMethodByName (.concrete (some exported) methodIdentity) name =
      if exported[cut]? = some name then some (methodIdentity cut) else none := by
  rw [typeMethodByName, GoLean.Sort.searchStrings_spec exported name cut bounded partition]
  cases exported[cut]? <;> simp

end GoLean.Reflect.TypeMethodByName
