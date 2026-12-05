namespace GoLean.Go.Types.CheckerCycleError

structure Declaration where
  position : Nat
  name : String
  typeName : Bool
  alias : Bool

abbrev Diagnostic := Nat × String
abbrev Emission := Option Nat × List Diagnostic

private def reference (previous following : Declaration) : Diagnostic :=
  (previous.position, "\t" ++ previous.name ++ " refers to " ++ following.name)

private def references (first current : Declaration) : List Declaration → List Diagnostic
  | [] => [reference current first]
  | next :: rest => reference current next :: references first next rest

private def aliasChange (first : Declaration) (start : Nat) : Option Nat :=
  if first.alias then some start else none

/-- Go 1.27.0, go/types/decl.go:254–299. This model takes the resolved
display names and a cycle with valid source positions as its inputs. -/
def cycleError (cycle : List Declaration) (start : Nat) : Option Emission :=
  match cycle.drop start with
  | [] => none
  | first :: suffix =>
    let rest := suffix ++ cycle.take start
    let change := aliasChange first start
    if rest.isEmpty then
      let introduction := if first.typeName then "invalid recursive type: "
        else "invalid cycle in declaration: "
      some (change, [(first.position, introduction ++ first.name ++ " refers to itself")])
    else
      let introduction := if first.typeName then "invalid recursive type "
        else "invalid cycle in declaration of "
      some (change, (first.position, introduction ++ first.name) :: references first first rest)

private theorem references_zip (first current : Declaration) (rest : List Declaration) :
    references first current rest =
      List.zipWith (fun previous following => (previous.position, "\t" ++ previous.name ++ " refers to " ++ following.name))
        (current :: rest) (rest ++ [first]) := by
  induction rest generalizing current with
  | nil => rfl
  | cons next rest ih => simp [references, reference, ih]

theorem selfReference (first : Declaration) :
    cycleError [first] 0 =
      some (if first.alias then some 0 else none, [(first.position,
        (if first.typeName then "invalid recursive type: " else "invalid cycle in declaration: ") ++
        first.name ++ " refers to itself")]) := rfl

theorem orderedCycle (cycle : List Declaration) (start : Nat) (first : Declaration)
    (suffix : List Declaration) (inside : cycle.drop start = first :: suffix)
    (multi : suffix ++ cycle.take start ≠ []) :
    cycleError cycle start =
      some (if first.alias then some start else none,
        (first.position, (if first.typeName then "invalid recursive type " else
          "invalid cycle in declaration of ") ++ first.name) ::
        List.zipWith (fun previous following => (previous.position, "\t" ++ previous.name ++ " refers to " ++ following.name))
          (first :: suffix ++ cycle.take start) (suffix ++ cycle.take start ++ [first])) := by
  simp [cycleError, inside, multi, aliasChange, references_zip]

end GoLean.Go.Types.CheckerCycleError
