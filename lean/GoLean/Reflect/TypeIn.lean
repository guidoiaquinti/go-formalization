import Init.Omega

namespace GoLean.Reflect.TypeIn

inductive Descriptor where
  | function (inputs : List Nat)
  | other (name : String)

/-- The input type list carries descriptor identities. The kind check
precedes indexing, whose diagnostic distinguishes a negative index. -/
def typeIn (descriptor : Descriptor) (index : Int) : Except String Nat :=
  match descriptor with
  | .other name => .error ("reflect: In of non-func type " ++ name)
  | .function inputs =>
    if index < 0 then .error s!"runtime error: index out of range [{index}]"
    else
      match inputs[index.toNat]? with
      | some identity => .ok identity
      | none => .error s!"runtime error: index out of range [{index}] with length {inputs.length}"

theorem typeIn_nonfunction (name : String) (index : Int) :
    typeIn (.other name) index = .error ("reflect: In of non-func type " ++ name) := rfl

theorem typeIn_negative (inputs : List Nat) (index : Int) (negative : index < 0) :
    typeIn (.function inputs) index = .error s!"runtime error: index out of range [{index}]" := by
  simp [typeIn, negative]

theorem typeIn_valid (inputs : List Nat) (index : Nat) (within : index < inputs.length) :
    typeIn (.function inputs) (.ofNat index) = .ok inputs[index] := by
  simp [typeIn, List.getElem?_eq_getElem within]

theorem typeIn_past_end (inputs : List Nat) (index : Nat) (outside : inputs.length ≤ index) :
    typeIn (.function inputs) (.ofNat index) =
      .error s!"runtime error: index out of range [{Int.ofNat index}] with length {inputs.length}" := by
  have nonnegative : ¬ (index : Int) < 0 := by omega
  simp [typeIn, nonnegative, List.getElem?_eq_none outside]

end GoLean.Reflect.TypeIn
