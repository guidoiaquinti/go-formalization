namespace GoLean.Reflect.ValueFieldsIter

structure Field where
  name : String
  tag : String
  embedded : Bool
  kind : String
  exported : Bool
  addressable : Bool
  payload : Int

inductive Receiver where
  | invalid
  | other (descriptor : String)
  | struct (fields : List Field)

def visitFields : Nat → List Field → List Field
  | _, [] => []
  | 0, field :: _ => [field]
  | budget + 1, field :: rest => field :: visitFields budget rest

/-- Go 1.27.0, src/reflect/value.go:2652–2670. First validate
the receiver's type, then visit direct fields in order while yield is true.
The budget counts successful continuations before a false return. -/
def valueFields (receiver : Receiver) (budget : Nat) : Except String (List Field) :=
  match receiver with
  | .invalid => .error "reflect: call of reflect.Value.Type on zero Value"
  | .other descriptor => .error ("reflect: Fields of non-struct type " ++ descriptor)
  | .struct fields => .ok (visitFields budget fields)

theorem visitFields_prefix (budget : Nat) (fields : List Field) :
    visitFields budget fields = fields.take (budget + 1) := by
  induction budget generalizing fields with
  | zero => cases fields <;> rfl
  | succ budget ih => cases fields <;> simp [visitFields, ih]

theorem valueFields_prefix (budget : Nat) (fields : List Field) :
    valueFields (.struct fields) budget = .ok (fields.take (budget + 1)) := by
  simp [valueFields, visitFields_prefix]

theorem valueFields_nonstruct (descriptor : String) (budget : Nat) :
    valueFields (.other descriptor) budget =
      .error ("reflect: Fields of non-struct type " ++ descriptor) := rfl

theorem valueFields_invalid (budget : Nat) :
    valueFields .invalid budget = .error "reflect: call of reflect.Value.Type on zero Value" := rfl

end GoLean.Reflect.ValueFieldsIter
