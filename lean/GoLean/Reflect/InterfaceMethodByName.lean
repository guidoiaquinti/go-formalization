import GoLean.Reflect.InterfaceMethod

namespace GoLean.Reflect.InterfaceMethodByName

open GoLean.Reflect.InterfaceMethod (Entry Method interfaceMethod)

private def firstIndex (query : Nat) (index : Nat) : List Entry → Option Nat
  | [] => none
  | head :: tail => if head.name == query then some index else firstIndex query (index + 1) tail

/-- Go 1.27.0, src/reflect/type.go:1050–1062. Compare only the
method name while searching the table, then delegate on the first hit. -/
def interfaceMethodByName (descriptor : Option (Nat × List Entry)) (query : Nat) :
    Option Method × Bool :=
  match descriptor with
  | none => (none, false)
  | some (owner, entries) =>
    match firstIndex query 0 entries with
    | none => (none, false)
    | some index => (interfaceMethod owner entries (Int.ofNat index), true)

private theorem index_miss (entries : List Entry) (query index : Nat)
    (miss : ∀ entry ∈ entries, entry.name ≠ query) :
    firstIndex query index entries = none := by
  induction entries generalizing index with
  | nil => rfl
  | cons head tail ih =>
    have headMiss := miss head (by simp)
    have tailMiss : ∀ entry ∈ tail, entry.name ≠ query := by
      intro entry mem
      exact miss entry (by simp [mem])
    simp [firstIndex, headMiss, ih (index + 1) tailMiss]

private theorem index_hit (before suffix : List Entry) (entry : Entry) (query index : Nat)
    (miss : ∀ prior ∈ before, prior.name ≠ query) (hit : entry.name = query) :
    firstIndex query index (before ++ entry :: suffix) = some (index + before.length) := by
  induction before generalizing index with
  | nil => simp [firstIndex, hit]
  | cons head tail ih =>
    have headMiss := miss head (by simp)
    have tailMiss : ∀ prior ∈ tail, prior.name ≠ query := by
      intro prior mem
      exact miss prior (by simp [mem])
    simp [firstIndex, headMiss, ih (index + 1) tailMiss]
    omega

theorem interfaceMethodByName_nil (query : Nat) :
    interfaceMethodByName none query = (none, false) := rfl

theorem interfaceMethodByName_miss (owner query : Nat) (entries : List Entry)
    (miss : ∀ entry ∈ entries, entry.name ≠ query) :
    interfaceMethodByName (some (owner, entries)) query = (none, false) := by
  simp [interfaceMethodByName, index_miss entries query 0 miss]

theorem interfaceMethodByName_first (owner query : Nat) (before suffix : List Entry)
    (entry : Entry) (miss : ∀ prior ∈ before, prior.name ≠ query) (hit : entry.name = query) :
    interfaceMethodByName (some (owner, before ++ entry :: suffix)) query =
      (interfaceMethod owner (before ++ entry :: suffix) (Int.ofNat before.length), true) := by
  simp [interfaceMethodByName, index_hit before suffix entry query 0 miss hit]

end GoLean.Reflect.InterfaceMethodByName
