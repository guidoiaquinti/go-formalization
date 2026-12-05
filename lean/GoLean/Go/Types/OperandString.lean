namespace GoLean.Go.Types.OperandString

inductive TypeView where
  | missing
  | untyped (name : String)
  | invalid
  | typed (text description constraint : String) (emptySet : Bool)

structure Operand where
  mode : Nat
  canonicalUntypedNil : Bool
  expression : Option String
  builtinName : String
  constantText : String
  typeView : TypeView

private def labels : List String :=
  ["invalid operand", "no value", "built-in", "type", "constant", "variable",
   "map index expression", "value", "nil", "comma, ok expression",
   "comma, error expression", "cgo function"]

private def expressionText (x : Operand) : String :=
  match x.expression with
  | some text => text
  | none =>
    if x.mode = 2 then x.builtinName
    else if x.mode = 3 then
      match x.typeView with
      | .typed text _ _ _ => text
      | .invalid => "invalid type"
      | .untyped name => name
      | .missing => "<nil>"
    else if x.mode = 4 then x.constantText
    else ""

private def typeParts (x : Operand) : String × String :=
  if x.mode < 4 then ("", "")
  else match x.typeView with
    | .missing => ("", "")
    | .untyped name => (name ++ " ", "")
    | .invalid => ("", " with invalid type")
    | .typed text description constraint emptySet =>
      ("", " of " ++ description ++ "type " ++ text ++
        (if constraint = "" then ""
         else " constrained by " ++ constraint ++
           (if emptySet then " with empty type set" else "")))

/-- Pinned go/types default qualifier, with text from delegated printers as
input. Nil receivers and invalid mode-byte indices panic. -/
def render : Option Operand → Except Unit String
  | none => .error ()
  | some x =>
    if x.mode = 7 && x.canonicalUntypedNil then .ok "nil"
    else match labels[x.mode]? with
    | none => .error ()
    | some label =>
      let expression := expressionText x
      let (before, suffix) := typeParts x
      let constant := if x.mode = 4 && x.constantText != expression then " " ++ x.constantText else ""
      let body := before ++ label ++ constant ++ suffix
      .ok (if expression = "" then body else expression ++ " (" ++ body ++ ")")


theorem nilReceiver : render none = .error () := rfl

theorem canonicalNil (x : Operand) (mode : x.mode = 7) (canonical : x.canonicalUntypedNil = true) :
    render (some x) = .ok "nil" := by
  simp [render, mode, canonical]

theorem unknownMode (x : Operand) (outside : 12 ≤ x.mode) :
    render (some x) = .error () := by
  have notValue : x.mode ≠ 7 := by omega
  have absent : labels[x.mode]? = none := List.getElem?_eq_none (by simpa [labels] using outside)
  simp [render, notValue, absent]

/-- Independently characterize the output around the selected expression,
using the mode label and type description projected from the operand. -/
theorem framing (x : Operand) (label : String)
    (entry : labels[x.mode]? = some label)
    (ordinary : ¬ (x.mode = 7 ∧ x.canonicalUntypedNil = true)) :
    render (some x) = .ok (
      let expr := expressionText x
      let extra := if x.mode = 4 ∧ expr ≠ x.constantText then " " ++ x.constantText else ""
      let body := (typeParts x).1 ++ label ++ extra ++ (typeParts x).2
      if expr.isEmpty then body else expr ++ " (" ++ body ++ ")") := by
  by_cases same : expressionText x = x.constantText
  · simp [render, entry, ordinary, Bool.and_eq_true, String.isEmpty_iff, same]
  · simp [render, entry, ordinary, Bool.and_eq_true, String.isEmpty_iff, same, Ne.symm same]

/-- Every recognized mode has its pinned diagnostic wording. -/
theorem modeWording (i : Fin 12) :
    render (some ⟨i.val, false, some "x", "", "x", .missing⟩) =
      .ok ((["x (invalid operand)", "x (no value)", "x (built-in)", "x (type)",
        "x (constant)", "x (variable)", "x (map index expression)", "x (value)", "x (nil)",
        "x (comma, ok expression)", "x (comma, error expression)", "x (cgo function)"][i.val]?).getD "") := by
  have valid := i.isLt
  have cases : i.val = 0 ∨ i.val = 1 ∨ i.val = 2 ∨ i.val = 3 ∨ i.val = 4 ∨
      i.val = 5 ∨ i.val = 6 ∨ i.val = 7 ∨ i.val = 8 ∨ i.val = 9 ∨ i.val = 10 ∨
      i.val = 11 := by omega
  rcases cases with h | h | h | h | h | h | h | h | h | h | h | h <;>
    rw [h] <;> rfl

theorem builtinWithoutExpression (name : String) (nonempty : name ≠ "") :
    render (some ⟨2, false, none, name, "", .missing⟩) = .ok (name ++ " (built-in)") := by
  simp [render, labels, expressionText, typeParts, nonempty, String.append_assoc]

theorem constantWithoutExpression (value kind : String) (nonempty : value ≠ "") :
    render (some ⟨4, false, none, "", value, .untyped kind⟩) =
      .ok (value ++ " (" ++ kind ++ " constant)") := by
  simp [render, labels, expressionText, typeParts, nonempty, String.append_assoc]

theorem valueWithConstraint (text description constraint : String) (emptySet : Bool)
    (present : constraint ≠ "") :
    render (some ⟨7, false, none, "", "", .typed text description constraint emptySet⟩) =
      .ok ("value of " ++ description ++ "type " ++ text ++ " constrained by " ++ constraint ++
        if emptySet then " with empty type set" else "") := by
  have literal : "value" ++ " of " = "value of " := rfl
  simp [render, labels, expressionText, typeParts, present, ← String.append_assoc, literal]

private def typeExpressionSpelling : TypeView → String
  | .missing => "<nil>"
  | .untyped name => name
  | .invalid => "invalid type"
  | .typed text _ _ _ => text

private def projectedExpression (x : Operand) : String :=
  x.expression.getD (match x.mode with
    | 2 => x.builtinName
    | 3 => typeExpressionSpelling x.typeView
    | 4 => x.constantText
    | _ => "")

private def projectedTypePrefix (x : Operand) : String :=
  match x.typeView with
  | .untyped name => if 4 ≤ x.mode then name ++ " " else ""
  | _ => ""

private def projectedTypeSuffix (x : Operand) : String :=
  match x.typeView with
  | .invalid => if 4 ≤ x.mode then " with invalid type" else ""
  | .typed text description constraint emptySet =>
    if 4 ≤ x.mode then
      " of " ++ description ++ "type " ++ text ++
        (if constraint.isEmpty then ""
         else " constrained by " ++ constraint ++
           (if emptySet then " with empty type set" else ""))
    else ""
  | _ => ""

private theorem expressionText_projected (x : Operand) :
    expressionText x = projectedExpression x := by
  rcases x with ⟨mode, canonical, expression, builtin, value, view⟩
  cases expression with
  | some text => rfl
  | none =>
    rcases mode with _ | _ | _ | _ | _ | _
    all_goals cases view <;> rfl

private theorem typeParts_projected (x : Operand) :
    typeParts x = (projectedTypePrefix x, projectedTypeSuffix x) := by
  by_cases hasDecoration : 4 ≤ x.mode
  · have notLow : ¬ x.mode < 4 := by omega
    cases t : x.typeView <;>
      simp [typeParts, projectedTypePrefix, projectedTypeSuffix, t, hasDecoration, notLow,
        String.isEmpty_iff]
  · have low : x.mode < 4 := by omega
    cases t : x.typeView <;>
      simp [typeParts, projectedTypePrefix, projectedTypeSuffix, t, hasDecoration, low]

/-- Characterize all ordinary formatting from the input fields, without
using the model's expression and type-description helpers in the result. -/
theorem projectedFraming (x : Operand) (label : String)
    (entry : labels[x.mode]? = some label)
    (ordinary : ¬ (x.mode = 7 ∧ x.canonicalUntypedNil = true)) :
    render (some x) = .ok (
      let expr := projectedExpression x
      let extra := if x.mode = 4 ∧ expr ≠ x.constantText then " " ++ x.constantText else ""
      let body := projectedTypePrefix x ++ label ++ extra ++ projectedTypeSuffix x
      if expr.isEmpty then body else expr ++ " (" ++ body ++ ")") := by
  rw [framing x label entry ordinary, expressionText_projected, typeParts_projected]

end GoLean.Go.Types.OperandString
