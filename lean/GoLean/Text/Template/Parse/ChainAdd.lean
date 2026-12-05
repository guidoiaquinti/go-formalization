namespace GoLean.Text.Template.Parse

inductive ChainAddError where
  | noDot
  | emptyField
  | nilReceiver

/-- Go 1.27.0, src/text/template/parse/node.go:545–554.
The optional list projects the receiver's Field slice. Validate and strip the
first byte before accessing the receiver, then append the remaining bytes. -/
def chainAdd (fields : Option (List (List Nat))) (field : List Nat) :
    Except ChainAddError (List (List Nat)) :=
  match field with
  | [] => .error .noDot
  | first :: rest =>
    if first != 46 then .error .noDot
    else if rest.isEmpty then .error .emptyField
    else match fields with
      | none => .error .nilReceiver
      | some old => .ok (old ++ [rest])

theorem chainAdd_empty (fields : Option (List (List Nat))) :
    chainAdd fields [] = .error .noDot := rfl

theorem chainAdd_noDot (fields : Option (List (List Nat))) (first : Nat) (rest : List Nat)
    (different : first ≠ 46) : chainAdd fields (first :: rest) = .error .noDot := by
  simp [chainAdd, different]

theorem chainAdd_dotOnly (fields : Option (List (List Nat))) :
    chainAdd fields [46] = .error .emptyField := rfl

theorem chainAdd_nil (first : Nat) (rest : List Nat) :
    chainAdd none (46 :: first :: rest) = .error .nilReceiver := rfl

theorem chainAdd_append (old : List (List Nat)) (first : Nat) (rest : List Nat) :
    chainAdd (some old) (46 :: first :: rest) = .ok (old ++ [first :: rest]) := rfl

end GoLean.Text.Template.Parse
