import GoLean.Go.Doc.ASTHelpers
import GoLean.Go.Doc.CollectValues

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat
abbrev MemberFields := List (Option (List (Option Bytes)))

inductive MemberSpec
  | ignored
  | nilTypeSpec
  | otherType
  | structureType (members : Option (Option MemberFields))
  | interfaceType (members : Option (Option MemberFields))

structure MemberType where
  name : Bytes
  specs : Option (List MemberSpec)

private def projectFields (shape : Option (Option MemberFields)) : Option (Option FieldSlice) :=
  shape.map (Option.map (fun _ => ⟨none, 0⟩))

private def fieldClass : MemberSpec → Except Unit (Option (Bool × MemberFields))
  | .ignored | .otherType => .ok none
  | .nilTypeSpec => .error ()
  | .structureType member => do
    let (_, isStruct) ← fields (.structureType (projectFields member))
    return some (isStruct, (member.join).getD [])
  | .interfaceType member => do
    let (_, isStruct) ← fields (.interfaceType (projectFields member))
    return some (isStruct, (member.join).getD [])

private def fieldWrites (name : Bytes) (field : Option (List (Option Bytes))) :
    List (Option (List Bytes)) :=
  match field with
  | none => [none]
  | some names =>
    names.map (Option.map (fun member => [name ++ 46 :: member]))

private def specWrites (name : Bytes) (wantStruct : Bool) (spec : MemberSpec) :
    List (Option (List Bytes)) :=
  match fieldClass spec with
  | .error () => [none]
  | .ok none => []
  | .ok (some (isStruct, members)) =>
    if wantStruct == isStruct then members.flatMap (fieldWrites name) else []

private def memberWrites (t : Option MemberType) (wantStruct : Bool) : List (Option (List Bytes)) :=
  match t with
  | none => [none]
  | some t =>
    match t.specs with
    | none => [none]
    | some specs => specs.flatMap (specWrites t.name wantStruct)

/-- Go 1.27.0, src/go/doc/doc.go:198–214. Only non-struct fields
    returned by the fields helper contribute interface method names. -/
def collectInterfaceMethods (receiver : Option (Option PackageSymbols)) (t : Option MemberType) :
    CollectValuesResult :=
  collectValues receiver (memberWrites t false)

/-- Go 1.27.0, src/go/doc/doc.go:216–232. Only struct fields returned
    by the fields helper contribute field names. -/
def collectStructFields (receiver : Option (Option PackageSymbols)) (t : Option MemberType) :
    CollectValuesResult :=
  collectValues receiver (memberWrites t true)

private def selectedWrites (name : Bytes) (wantStruct : Bool) :
    MemberSpec → List (Option (List Bytes))
  | .ignored | .otherType => []
  | .nilTypeSpec | .structureType none | .interfaceType none => [none]
  | .structureType (some xs) => if wantStruct then (xs.getD []).flatMap (fieldWrites name) else []
  | .interfaceType (some xs) => if wantStruct then [] else (xs.getD []).flatMap (fieldWrites name)

private theorem specWrites_selected (name : Bytes) (wantStruct : Bool) (spec : MemberSpec) :
    specWrites name wantStruct spec = selectedWrites name wantStruct spec := by
  cases spec with
  | ignored | otherType | nilTypeSpec => rfl
  | structureType entries | interfaceType entries =>
    cases entries <;> cases wantStruct <;> rfl

/-- Ignore every valid struct spec, but a malformed type pointer panics
    before classification. Qualified names are processed in spec order. -/
theorem collectInterfaceMethods_spec (receiver : Option (Option PackageSymbols)) (name : Bytes)
    (specs : List MemberSpec) :
    collectInterfaceMethods receiver (some ⟨name, some specs⟩) =
      collectValues receiver (specs.flatMap (selectedWrites name false)) := by
  simp only [collectInterfaceMethods, memberWrites]
  rw [show specWrites name false = selectedWrites name false from funext (specWrites_selected name false)]

/-- Ignore every valid interface spec, but a malformed type pointer
    panics before classification. Qualified names are processed in spec order. -/
theorem collectStructFields_spec (receiver : Option (Option PackageSymbols)) (name : Bytes)
    (specs : List MemberSpec) :
    collectStructFields receiver (some ⟨name, some specs⟩) =
      collectValues receiver (specs.flatMap (selectedWrites name true)) := by
  simp only [collectStructFields, memberWrites]
  rw [show specWrites name true = selectedWrites name true from funext (specWrites_selected name true)]

theorem collectInterfaceMethods_named (syms : PackageSymbols) (name : Bytes) (names : List Bytes) :
    collectInterfaceMethods (some (some syms))
      (some ⟨name, some [.interfaceType (some (some [some (names.map some)]))]⟩) =
      ⟨false, some (some fun key =>
        if key ∈ names.map (fun member => name ++ 46 :: member) then some true else syms key)⟩ := by
  rw [collectInterfaceMethods_spec]
  simp only [List.flatMap_cons, List.flatMap_nil, List.append_nil, selectedWrites, Bool.false_eq_true,
    ↓reduceIte, Option.getD_some, fieldWrites, List.map_map]
  rw [collectValues_spec]
  have noFailures (xs : List Bytes) :
      ((xs.map (fun x => some [name ++ 46 :: x])).any Option.isNone) = false ∧
        (((xs.map (fun x => some [name ++ 46 :: x])).takeWhile Option.isSome).filterMap id).flatten =
          xs.map (fun x => name ++ 46 :: x) := by
    induction xs with
    | nil => exact ⟨rfl, rfl⟩
    | cons h t ih =>
      simpa only [List.map_cons, List.any_cons, Option.isNone_some, Bool.false_or,
        List.takeWhile_cons, Option.isSome_some, ↓reduceIte, List.filterMap_cons, id_eq,
        List.flatten_cons, List.singleton_append, List.cons.injEq, true_and] using ih
  have ok := noFailures names
  simp only [Function.comp_def, Option.map_some, ok.1]
  congr 3
  funext key
  change (if key ∈ (((names.map (fun x => some [name ++ 46 :: x])).takeWhile
    Option.isSome).filterMap id).flatten then some true else syms key) = _
  rw [ok.2]

theorem collectStructFields_named (syms : PackageSymbols) (name : Bytes) (names : List Bytes) :
    collectStructFields (some (some syms))
      (some ⟨name, some [.structureType (some (some [some (names.map some)]))]⟩) =
      ⟨false, some (some fun key =>
        if key ∈ names.map (fun member => name ++ 46 :: member) then some true else syms key)⟩ := by
  rw [collectStructFields_spec, ← collectInterfaceMethods_named]
  rw [collectInterfaceMethods_spec]
  rfl

end GoLean.Go.Doc
