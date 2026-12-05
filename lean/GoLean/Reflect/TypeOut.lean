namespace GoLean.Reflect.TypeOut

inductive Descriptor where
  | function (results : List Nat)
  | other (name : String)

/-- Go 1.27.0, src/reflect/type.go:844–850. On a genuine function
the ABI output slice supplies the original type descriptor at index i.
Slice indexing distinguishes negative and nonnegative invalid indexes. -/
def typeOut (descriptor : Descriptor) (index : Int) : Except String Nat :=
  match descriptor with
  | .other name => .error ("reflect: Out of non-func type " ++ name)
  | .function results =>
    if index < 0 then .error s!"runtime error: index out of range [{index}]"
    else
      match results[index.toNat]? with
      | some result => .ok result
      | none => .error s!"runtime error: index out of range [{index}] with length {results.length}"

theorem typeOut_valid (results : List Nat) (index : Nat) (inBounds : index < results.length) :
    typeOut (.function results) (Int.ofNat index) = .ok (results[index]'inBounds) := by
  simp [typeOut, inBounds]

theorem typeOut_negative (results : List Nat) (index : Int) (negative : index < 0) :
    typeOut (.function results) index = .error s!"runtime error: index out of range [{index}]" := by
  simp [typeOut, negative]

theorem typeOut_too_large (results : List Nat) (index : Int)
    (nonnegative : 0 ≤ index) (outside : results.length ≤ index.toNat) :
    typeOut (.function results) index =
      .error s!"runtime error: index out of range [{index}] with length {results.length}" := by
  simp [typeOut, Int.not_lt.mpr nonnegative, List.getElem?_eq_none outside]

theorem typeOut_nonfunction (name : String) (index : Int) :
    typeOut (.other name) index = .error ("reflect: Out of non-func type " ++ name) := rfl

end GoLean.Reflect.TypeOut
