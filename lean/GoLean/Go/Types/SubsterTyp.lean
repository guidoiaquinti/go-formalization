namespace GoLean.Go.Types.SubsterTyp

inductive Ty where
  | absent
  | basic (identity : Nat)
  | param (identity : Nat)
  | array (length : Int) (elem : Ty)
  | slice (elem : Ty)
  | pointer (base : Ty)
  | map (key elem : Ty)
  | channel (dir : Nat) (elem : Ty)

abbrev Mapping := Nat → Option Ty
abbrev Outcome := Except Unit (Bool × Ty)

private def forLeaf (parameter : Nat) (replacement : Option Ty) : Bool × Ty :=
  match replacement with
  | none => (false, .param parameter)
  | some (.param identity) => (identity != parameter, .param identity)
  | some result => (true, result)

private def withChild (result : Outcome) (ctor : Ty → Ty) : Outcome :=
  match result with
  | .error () => .error ()
  | .ok (changed, child) => .ok (changed, ctor child)

private def validElement (original : Ty) (result : Outcome) : Outcome :=
  match original with
  | .absent => .ok (true, .basic 0)
  | _ => result

/-- Go 1.27.0, go/types/subst.go:92–148, 305–317 and 346–364.
The modeled domain includes basic and parameter leaves and the
array, slice, pointer, map and channel recursion. A true flag means
the root descriptor changes. Nil array and slice elements become
the Invalid basic descriptor (class zero); required subtypes panic. -/
def substType (mapping : Mapping) : Ty → Outcome
  | .absent => .error ()
  | .basic identity => .ok (false, .basic identity)
  | .param identity => .ok (forLeaf identity (mapping identity))
  | .array length elem =>
    withChild (validElement elem (substType mapping elem)) (.array length)
  | .slice elem => withChild (validElement elem (substType mapping elem)) .slice
  | .pointer base => withChild (substType mapping base) .pointer
  | .channel dir elem => withChild (substType mapping elem) (.channel dir)
  | .map key elem =>
    match substType mapping key with
    | .error () => .error ()
    | .ok (changedKey, newKey) =>
      match substType mapping elem with
      | .error () => .error ()
      | .ok (changedElem, newElem) => .ok (changedKey || changedElem, .map newKey newElem)

theorem basic_passthrough (mapping : Mapping) (identity : Nat) :
    substType mapping (.basic identity) = .ok (false, .basic identity) := rfl

theorem param_miss (mapping : Mapping) (identity : Nat) (miss : mapping identity = none) :
    substType mapping (.param identity) = .ok (false, .param identity) := by
  simp [substType, forLeaf, miss]

theorem param_rename (mapping : Mapping) (identity replacement : Nat)
    (outcome : mapping identity = some (.param replacement)) :
    substType mapping (.param identity) = .ok (replacement != identity, .param replacement) := by
  simp [substType, forLeaf, outcome]

theorem param_replacement (mapping : Mapping) (identity : Nat) (replacement : Ty)
    (outcome : mapping identity = some replacement)
    (notParameter : ∀ id, replacement ≠ .param id) :
    substType mapping (.param identity) = .ok (true, replacement) := by
  cases replacement <;> simp [substType, forLeaf, outcome] at *

theorem absent_elem_class (mapping : Mapping) (length : Int) (dir : Nat) :
    substType mapping .absent = .error () ∧
    substType mapping (.array length .absent) = .ok (true, .array length (.basic 0)) ∧
    substType mapping (.slice .absent) = .ok (true, .slice (.basic 0)) ∧
    substType mapping (.pointer .absent) = .error () ∧
    substType mapping (.channel dir .absent) = .error () := by
  simp [substType, validElement, withChild]

theorem map_substitutes_both (mapping : Mapping) (key elem newKey newElem : Ty)
    (keyChanged elemChanged : Bool)
    (keyResult : substType mapping key = .ok (keyChanged, newKey))
    (elemResult : substType mapping elem = .ok (elemChanged, newElem)) :
    substType mapping (.map key elem) =
      .ok (keyChanged || elemChanged, .map newKey newElem) := by
  simp [substType, keyResult, elemResult]

theorem map_required_children (mapping : Mapping) (key elem : Ty) :
    substType mapping (.map key elem) =
      (substType mapping key).bind (fun (keyChanged, newKey) =>
        (substType mapping elem).map (fun (elemChanged, newElem) =>
          (keyChanged || elemChanged, .map newKey newElem))) := by
  cases hk : substType mapping key with
  | error fault => cases fault; simp [substType, Except.bind, hk]
  | ok pair =>
    rcases pair with ⟨keyChanged, newKey⟩
    cases he : substType mapping elem with
    | error fault => cases fault; simp [substType, Except.bind, Except.map, hk, he]
    | ok pair => rcases pair with ⟨elemChanged, newElem⟩; simp [substType, Except.bind, Except.map, hk, he]

theorem required_children (mapping : Mapping) (elem : Ty) (dir : Nat) :
    substType mapping (.pointer elem) = (substType mapping elem).map
      (fun (changed, result) => (changed, .pointer result)) ∧
    substType mapping (.channel dir elem) = (substType mapping elem).map
      (fun (changed, result) => (changed, .channel dir result)) := by
  cases h : substType mapping elem with
  | error fault => cases fault; simp [substType, withChild, Except.map, h]
  | ok pair => rcases pair with ⟨changed, result⟩; simp [substType, withChild, Except.map, h]

theorem optional_children (mapping : Mapping) (elem : Ty) (length : Int)
    (present : elem ≠ .absent) :
    substType mapping (.array length elem) = (substType mapping elem).map
      (fun (changed, result) => (changed, .array length result)) ∧
    substType mapping (.slice elem) = (substType mapping elem).map
      (fun (changed, result) => (changed, .slice result)) := by
  cases elem <;>
    (try contradiction) <;>
    simp [substType, validElement, withChild, Except.map] <;> (try rfl) <;>
    split <;> simp_all

end GoLean.Go.Types.SubsterTyp
