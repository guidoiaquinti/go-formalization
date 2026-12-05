namespace GoLean.Reflect.ValueMethodsIter

inductive Method where
  | alpha | middle | zulu

def methodName : Method → String
  | .alpha => "Alpha"
  | .middle => "Middle"
  | .zulu => "Zulu"

def call (state argument : Int) : Method → Int × Int
  | .alpha => (state + argument, state)
  | .middle => let next := state + argument; (next, next)
  | .zulu => (3 * state - argument, state)

def visit : Nat → Int → Int → List Method → List (String × Int) × Int
  | 0, state, _, _ => ([], state)
  | _, state, _, [] => ([], state)
  | budget + 1, state, argument, method :: rest =>
    let (result, updated) := call state argument method
    let (tail, final) := visit budget updated argument rest
    ((methodName method, result) :: tail, final)

inductive Receiver where
  | invalid
  | nilInterface (hasMethods : Bool)
  | ready (state : Int) (methods : List Method)

/-- Go 1.27.0, src/reflect/value.go:1904–1938, 2671–2693.
Type lookup can panic before iteration. The indexed method lookup
and the callback's bound calls happen only when the sequence runs. -/
def valueMethods (receiver : Receiver) (budget : Nat) (argument : Int) :
    Except String (Except String (List (String × Int) × Int)) :=
  match receiver with
  | .invalid => .error "reflect: call of reflect.Value.Type on zero Value"
  | .nilInterface true => .ok (.error "reflect: Method on nil interface value")
  | .nilInterface false => .ok (.ok ([], 0))
  | .ready state methods => .ok (.ok (visit (budget + 1) state argument methods))

private theorem visit_names (limit : Nat) (state argument : Int) (methods : List Method) :
    (visit limit state argument methods).1.map Prod.fst = (methods.take limit).map methodName := by
  induction limit generalizing state methods with
  | zero => rfl
  | succ limit ih =>
    cases methods with
    | nil => rfl
    | cons method rest => simp [visit, ih]

theorem valueMethods_order (state argument : Int) (methods : List Method) (budget : Nat) :
    (valueMethods (.ready state methods) budget argument).map
      (fun result => result.map (fun visited => visited.1.map Prod.fst)) =
      .ok (.ok ((methods.take (budget + 1)).map methodName)) := by
  simp only [valueMethods, Except.map, visit_names]

theorem valueMethods_pointer_early (state argument : Int) :
    valueMethods (.ready state [.alpha, .middle, .zulu]) 0 argument =
      .ok (.ok ([("Alpha", state + argument)], state)) := rfl

theorem valueMethods_pointer_mutation (state argument : Int) :
    valueMethods (.ready state [.alpha, .middle, .zulu]) 2 argument =
      .ok (.ok ([("Alpha", state + argument), ("Middle", state + argument),
        ("Zulu", 3 * (state + argument) - argument)], state + argument)) := rfl

theorem valueMethods_nil_interface (budget : Nat) (argument : Int) :
    valueMethods (.nilInterface false) budget argument = .ok (.ok ([], 0)) ∧
    valueMethods (.nilInterface true) budget argument =
      .ok (.error "reflect: Method on nil interface value") := by
  simp [valueMethods]

theorem valueMethods_invalid (budget : Nat) (argument : Int) :
    valueMethods .invalid budget argument =
      .error "reflect: call of reflect.Value.Type on zero Value" := rfl

end GoLean.Reflect.ValueMethodsIter
