namespace GoLean.Go.Types.Comparability

inductive TypeTerms where
  | empty
  | universe (comparable : Bool)
  | specific (types : List Nat)

inductive TypeShape where
  | basic (untypedNil : Bool)
  | pointerOrChan
  | record (fields : List Nat)
  | array (element : Nat)
  | interface (typeParameter : Bool) (terms : TypeTerms)
  | unsupported
  deriving Inhabited

inductive Failure where
  | unadorned
  | structField (field : Nat)
  | arrayType (input : Nat)
  | emptyTypeSet
  | incomparableTypeSet
  deriving DecidableEq

abbrev Seen := List (Nat × Bool)
abbrev Result := Option Failure × Seen

private def firstRejected (check : Nat → Seen → Result) :
    List Nat → Seen → Option Nat × Seen
  | [], seen => (none, seen)
  | field :: rest, seen =>
    let (result, next) := check field seen
    if result.isSome then (some field, next) else firstRejected check rest next

/-- The graph records each original type's underlying shape. A recursive
    descent marks the original type identity before consulting that shape. -/
private def visit (graph : Array TypeShape) (dynamic : Bool) :
    Nat → Nat → Seen → Result
  | 0, _, seen => (some .unadorned, seen)
  | fuel + 1, id, seen =>
    if seen.lookup id == some true then (none, seen)
    else
      let marked := (id, true) :: seen.filter (fun entry => entry.1 != id)
      let descend := visit graph dynamic fuel
      match graph[id]?.getD .unsupported with
      | .basic untypedNil => (if untypedNil then some .unadorned else none, marked)
      | .pointerOrChan => (none, marked)
      | .record fields =>
        let (failure, entered) := firstRejected descend fields marked
        (failure.map Failure.structField, entered)
      | .array element =>
        let (failure, entered) := descend element marked
        (failure.map (fun _ => Failure.arrayType id), entered)
      | .interface parameter terms =>
        if dynamic && !parameter then (none, marked)
        else match terms with
          | .empty => (some .emptyTypeSet, marked)
          | .universe comparable => (if comparable then none else some .incomparableTypeSet, marked)
          | .specific types =>
            let (failure, entered) := firstRejected descend types marked
            (failure.map (fun _ => Failure.incomparableTypeSet), entered)
      | .unsupported => (some .unadorned, marked)

/-- Go 1.27.0 src/go/types/predicates.go:160–208. The bound is enough for
    a path through every graph node plus one repeated-node check. -/
def comparableType (graph : Array TypeShape) (id : Nat) (dynamic : Bool)
    (seen : Seen) : Result :=
  visit graph dynamic (graph.size + 1) id seen

def comparable (graph : Array TypeShape) (id : Nat) : Bool :=
  (comparableType graph id true []).1.isNone

theorem comparableType_seen (g : Array TypeShape) (id : Nat) (dynamic : Bool) (seen : Seen)
    (marked : seen.lookup id == some true) :
    comparableType g id dynamic seen = (none, seen) := by
  simp [comparableType, visit, marked]

theorem comparable_dynamic_interface :
    comparable #[.interface false .empty] 0 = true ∧
    comparable #[.interface true .empty] 0 = false := by decide

end GoLean.Go.Types.Comparability
