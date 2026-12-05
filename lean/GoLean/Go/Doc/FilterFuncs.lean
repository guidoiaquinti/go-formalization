import Init.Data.List.TakeDrop

namespace GoLean.Go.Doc

structure FilterFuncCell where
  identity : Nat
  name : List Nat
  /-- Observed response at this visit; none is a callback panic. -/
  response : Option Bool

structure FilterFuncView where
  length : Nat
  backing : Option (List (Option FilterFuncCell))

structure FilterFuncResult where
  length : Option Nat
  backing : Option (List (Option FilterFuncCell))
  calls : List (List Nat)

private def scanFilterFuncs (callback : Bool) :
    List (Option FilterFuncCell) → Bool × List (Option FilterFuncCell) × List (List Nat)
  | [] => (true, [], [])
  | none :: _ => (false, [], [])
  | some cell :: rest =>
    if !callback then (false, [], []) else
      match cell.response with
      | none => (false, [], [cell.name])
      | some keep =>
        let (ok, kept, calls) := scanFilterFuncs callback rest
        (ok, if keep then some cell :: kept else kept, cell.name :: calls)

/-- Go 1.27.0, src/go/doc/filter.go:65–74. With callbacks that do not modify
the input, the write index is at most the read index; preserving the accepted
identities at the front therefore leaves the future scan unchanged. -/
def filterFuncs (view : FilterFuncView) (callback : Bool) : FilterFuncResult :=
  let (ok, kept, calls) := scanFilterFuncs callback ((view.backing.getD []).take view.length)
  ⟨if ok then some kept.length else none,
    view.backing.map (fun old => kept ++ old.drop kept.length), calls⟩

private def decided (callback : Bool) (cell : Option FilterFuncCell) : Bool :=
  callback && (cell.bind FilterFuncCell.response).isSome

private def retained (cell : Option FilterFuncCell) : Bool :=
  cell.bind FilterFuncCell.response == some true

private def calledName (callback : Bool) (cell : Option FilterFuncCell) : Option (List Nat) :=
  if callback then cell.map FilterFuncCell.name else none

private theorem scanFilterFuncs_spec (callback : Bool) (cells : List (Option FilterFuncCell)) :
    let visited := cells.takeWhile (decided callback)
    scanFilterFuncs callback cells =
      (cells.all (decided callback), visited.filter retained,
        visited.filterMap (calledName callback) ++
          ((cells.drop visited.length).head?.bind id).toList.filterMap
            (fun cell => calledName callback (some cell))) := by
  induction cells with
  | nil => rfl
  | cons cell rest ih =>
    cases cell with
    | none => simp [scanFilterFuncs, decided]
    | some cell =>
      cases callback
      · rfl
      · cases reply : cell.response with
        | none =>
          simp [scanFilterFuncs, decided, calledName, reply]
        | some keep =>
          cases keep <;> simp [scanFilterFuncs, decided, calledName, retained, reply, ih]

theorem filterFuncs_spec (view : FilterFuncView) (callback : Bool) :
    let cells := (view.backing.getD []).take view.length
    let visited := cells.takeWhile (decided callback)
    let accepted := visited.filter retained
    filterFuncs view callback =
      ⟨if cells.all (decided callback) then some accepted.length else none,
        view.backing.map (fun old => accepted ++ old.drop accepted.length),
        visited.filterMap (calledName callback) ++
          ((cells.drop visited.length).head?.bind id).toList.filterMap
            (fun cell => calledName callback (some cell))⟩ := by
  simp [filterFuncs, scanFilterFuncs_spec]

end GoLean.Go.Doc
