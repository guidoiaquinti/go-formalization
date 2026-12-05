namespace GoLean.Text.Template.Parse

/-- Go 1.27.0, src/text/template/parse/node.go:736–738.
The optional byte list projects the receiver to its original spelling. -/
def numberNodeString (text : Option (List Nat)) : Option (List Nat) :=
  text

/-- Go 1.27.0, src/text/template/parse/node.go:740–742.
Evaluate String before performing a builder write, even for empty text. -/
def numberNodeWriteTo (text builder : Option (List Nat)) : Bool × Option (List Nat) :=
  match numberNodeString text, builder with
  | some spelling, some initial => (true, some (initial ++ spelling))
  | _, _ => (false, builder)

theorem numberNodeString_spec (text : Option (List Nat)) : numberNodeString text = text := rfl

theorem numberNodeWriteTo_spec (text builder : Option (List Nat)) :
    numberNodeWriteTo text builder =
      match text, builder with
      | some spelling, some initial => (true, some (initial ++ spelling))
      | _, _ => (false, builder) := by
  cases text <;> cases builder <;> rfl

end GoLean.Text.Template.Parse
