namespace GoLean.Go.Types.CheckerTermination

inductive Statement where
  | ordinary
  | empty
  | call (predeclaredPanic : Bool)
  | returnStmt
  | goto
  | fallthrough
  | breakStmt (target : Option Nat)
  | labeled (name : Nat) (body : Statement)
  | block (body : List Statement)
  | conditional (body : Statement) (alternative : Option Statement)
  | loop (hasCondition : Bool) (body : Statement)
  | rangeLoop (body : Statement)
  | switchStmt (clauses : List (Bool × Statement))
  | selectStmt (clauses : List Statement)

private def breakTargets (target : Option Nat) (implicit : Bool) :
    Nat → Statement → Bool
  | 0, _ => false
  | fuel + 1, s =>
    match s with
    | .breakStmt none => implicit
    | .breakStmt (some name) => target == some name
    | .labeled _ body => breakTargets target implicit fuel body
    | .block children => children.any (breakTargets target implicit fuel)
    | .conditional body alt =>
      breakTargets target implicit fuel body || alt.any (breakTargets target implicit fuel)
    | .loop _ body | .rangeLoop body =>
      target.isSome && breakTargets target false fuel body
    | .switchStmt arms =>
      target.isSome && arms.any (fun (_, body) => breakTargets target false fuel body)
    | .selectStmt arms =>
      target.isSome && arms.any (breakTargets target false fuel)
    | _ => false

private def trailingStatement (body : List Statement) : Option Statement :=
  body.reverse.find? fun s => match s with
    | .empty => false
    | _ => true

private def terminates : Nat → Option Nat → Statement → Bool
  | 0, _, _ => false
  | fuel + 1, label, s =>
    match s with
    | .returnStmt | .goto | .fallthrough => true
    | .call panic => panic
    | .labeled name body => terminates fuel (some name) body
    | .block body => (trailingStatement body).any (terminates fuel none)
    | .conditional body alternative =>
      terminates fuel none body && alternative.any (terminates fuel none)
    | .loop cond body => !cond && !breakTargets label true fuel body
    | .switchStmt arms =>
      arms.any Prod.fst && arms.all fun (_, body) =>
        terminates fuel none body && !breakTargets label true fuel body
    | .selectStmt arms =>
      arms.all fun body => terminates fuel none body && !breakTargets label true fuel body
    | _ => false

/-- Go 1.27.0, go/types/return.go:17–176. The statement tree retains
label identity and the checker's resolution of a call to predeclared panic.
The supplied fuel must exceed the tree's nesting depth. -/
def checkerIsTerminating (fuel : Nat) (s : Statement) (label : Option Nat := none) : Bool :=
  terminates fuel label s

theorem checkerIsTerminating_panic_and_return (fuel : Nat) (label : Option Nat) (panic : Bool) :
    checkerIsTerminating (fuel + 1) (.call panic) label = panic ∧
    checkerIsTerminating (fuel + 1) .returnStmt label = true := by
  exact ⟨rfl, rfl⟩

theorem checkerIsTerminating_return_with_empties (fuel : Nat) (label : Option Nat) (count : Nat) :
    checkerIsTerminating (fuel + 2) (.block (.returnStmt :: List.replicate count .empty)) label = true := by
  have noneFound : (List.replicate count Statement.empty).find?
      (fun s => match s with | .empty => false | _ => true) = none := by
    induction count with
    | zero => rfl
    | succ count ih => simp [List.replicate_succ, ih]
  simp [checkerIsTerminating, terminates, trailingStatement, List.find?_append, noneFound]

theorem checkerIsTerminating_nested_break (fuel outer : Nat) :
    checkerIsTerminating (fuel + 8)
      (.labeled outer (.loop false (.block [.loop false (.block [.breakStmt none])]))) = true ∧
    checkerIsTerminating (fuel + 8)
      (.labeled outer (.loop false (.block [.loop false (.block [.breakStmt (some outer)])]))) =
      false := by
  simp [checkerIsTerminating, terminates, breakTargets]

theorem checkerIsTerminating_branch_requirements (fuel : Nat) (label : Option Nat) :
    checkerIsTerminating (fuel + 8) (.conditional (.block [.returnStmt]) none) label = false ∧
    checkerIsTerminating (fuel + 8) (.conditional (.block [.returnStmt]) (some (.block [.returnStmt]))) label = true ∧
    checkerIsTerminating (fuel + 8) (.switchStmt [(false, .block [.returnStmt])]) label = false ∧
    checkerIsTerminating (fuel + 8) (.switchStmt [(true, .block [.returnStmt])]) label = true ∧
    checkerIsTerminating (fuel + 8) (.selectStmt []) label = true := by
  exact ⟨rfl, rfl, rfl, rfl, rfl⟩

theorem checkerIsTerminating_conditional (fuel : Nat) (label : Option Nat)
    (body alternative : Statement) :
    checkerIsTerminating (fuel + 1) (.conditional body (some alternative)) label =
      (checkerIsTerminating fuel body && checkerIsTerminating fuel alternative) := rfl

theorem checkerIsTerminating_switch_needs_default (fuel : Nat) (label : Option Nat)
    (arms : List (Bool × Statement)) (noDefault : arms.any Prod.fst = false) :
    checkerIsTerminating (fuel + 1) (.switchStmt arms) label = false := by
  simp [checkerIsTerminating, terminates, noDefault]

theorem checkerIsTerminating_conditioned_loop (fuel : Nat) (label : Option Nat) (body : Statement) :
    checkerIsTerminating (fuel + 1) (.loop true body) label = false := rfl

end GoLean.Go.Types.CheckerTermination
