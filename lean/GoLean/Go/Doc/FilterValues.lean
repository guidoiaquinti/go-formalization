import Init.Data.List.TakeDrop

namespace GoLean.Go.Doc

structure ValueFilterCall where
  name : List Nat
  response : Option Bool

structure FilterValueCell where
  identity : Nat
  /-- Declaration names in matchDecl visit order, with none marking a nil
      AST pointer dereference at that position. -/
  names : List (Option ValueFilterCall)

structure FilterValueView where
  length : Nat
  backing : Option (List (Option FilterValueCell))

structure FilterValueResult where
  length : Option Nat
  backing : Option (List (Option FilterValueCell))
  calls : List (List Nat)

private def matchValue (callback : Bool) :
    List (Option ValueFilterCall) → Option Bool × List (List Nat)
  | [] => (some false, [])
  | none :: _ => (none, [])
  | some call :: rest =>
    if !callback then (none, [])
    else
      match call.response with
      | none => (none, [call.name])
      | some true => (some true, [call.name])
      | some false =>
        let (decision, calls) := matchValue callback rest
        (decision, call.name :: calls)

private def scanValues (callback : Bool) :
    List (Option FilterValueCell) → Bool × List (Option FilterValueCell) × List (List Nat)
  | [] => (true, [], [])
  | none :: _ => (false, [], [])
  | some cell :: rest =>
    let (decision, calls) := matchValue callback cell.names
    match decision with
    | none => (false, [], calls)
    | some keep =>
      let (ok, kept, further) := scanValues callback rest
      (ok, if keep then some cell :: kept else kept, calls ++ further)

/-- Go 1.27.0, src/go/doc/filter.go:54–63. The read position always stays
    at or ahead of the write position. With callbacks that do not alter
    the slice or AST, the scan therefore reads the original entries.
    The live backing reflects the prefix of completed writes even on panic. -/
def filterValues (view : FilterValueView) (callback : Bool) : FilterValueResult :=
  let (ok, kept, calls) := scanValues callback ((view.backing.getD []).take view.length)
  ⟨if ok then some kept.length else none,
    view.backing.map (fun old => kept ++ old.drop kept.length), calls⟩

private def decision (callback : Bool) (cell : Option FilterValueCell) :
    Option Bool × List (List Nat) :=
  cell.elim (none, []) (fun cell => matchValue callback cell.names)

private def decided (callback : Bool) (cell : Option FilterValueCell) : Bool :=
  (decision callback cell).1.isSome

private theorem scanValues_spec (callback : Bool) (cells : List (Option FilterValueCell)) :
    let processed := cells.takeWhile (decided callback)
    scanValues callback cells =
      (cells.all (decided callback),
        processed.filter (fun cell => (decision callback cell).1 == some true),
        processed.flatMap (fun cell => (decision callback cell).2) ++
          ((cells.drop processed.length).head?.map (fun cell => (decision callback cell).2)).getD []) := by
  induction cells with
  | nil => rfl
  | cons cell rest ih =>
    cases cell with
    | none => rfl
    | some cell =>
      cases seen : matchValue callback cell.names with
      | mk reply trace =>
        cases reply with
        | none => simp [scanValues, decided, decision, seen]
        | some keep =>
          cases keep <;> simp [scanValues, decided, decision, seen, ih, List.append_assoc]

theorem filterValues_spec (view : FilterValueView) (callback : Bool) :
    let cells := (view.backing.getD []).take view.length
    let completed := cells.takeWhile (decided callback)
    let accepted := completed.filter (fun cell => (decision callback cell).1 == some true)
    filterValues view callback =
      ⟨if cells.all (decided callback) then some accepted.length else none,
        view.backing.map (fun old => accepted ++ old.drop accepted.length),
        completed.flatMap (fun cell => (decision callback cell).2) ++
          ((cells.drop completed.length).head?.map (fun cell => (decision callback cell).2)).getD []⟩ := by
  simp [filterValues, scanValues_spec]

private def continues (callback : Bool) (call : Option ValueFilterCall) : Bool :=
  callback && (call.bind ValueFilterCall.response == some false)

private def callName (callback : Bool) (call : Option ValueFilterCall) : Option (List Nat) :=
  if callback then call.map ValueFilterCall.name else none

/-- Declaration matching considers only the first non-rejecting decision.
    A panicking callback itself still appears in the trace. -/
private theorem matchValue_spec (callback : Bool) (names : List (Option ValueFilterCall)) :
    let rejected := names.takeWhile (continues callback)
    let stop := (names.drop rejected.length).head?
    matchValue callback names =
      (match stop with
       | none => some false
       | some call => if callback then call.bind ValueFilterCall.response else none,
       rejected.filterMap (callName callback) ++ (stop.bind (callName callback)).toList) := by
  induction names with
  | nil => rfl
  | cons call rest ih =>
    cases call with
    | none => simp [matchValue, continues, callName]
    | some call =>
      cases callback
      · rfl
      · cases reply : call.response with
        | none => simp [matchValue, continues, callName, reply]
        | some answer =>
          cases answer <;> simp [matchValue, continues, callName, reply, ih]

theorem filterValues_matchOrder (view : FilterValueView) (callback : Bool) :
    let cells := (view.backing.getD []).take view.length
    let complete := cells.takeWhile (decided callback)
    (filterValues view callback).calls =
      complete.flatMap (fun cell => (decision callback cell).2) ++
        ((cells.drop complete.length).head?.map (fun cell =>
          match cell with
          | none => []
          | some cell =>
            let rejected := cell.names.takeWhile (continues callback)
            let stop := (cell.names.drop rejected.length).head?
            rejected.filterMap (callName callback) ++ (stop.bind (callName callback)).toList)).getD [] := by
  rw [filterValues_spec]
  simp only
  apply congrArg (fun tail => _ ++ tail)
  generalize stopped : (List.drop _ _).head? = stop
  rcases stop with _ | cell
  · rfl
  · cases cell with
    | none => rfl
    | some cell =>
      simp only [Option.map_some, Option.getD_some, decision, Option.elim_some]
      rw [matchValue_spec]

end GoLean.Go.Doc
