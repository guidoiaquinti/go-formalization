import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerRecordSelection

open GoLean.Go.Types.CheckerRecordSelection

private def showInfo (info : Info) : String :=
  let keys := List.range 3
  let uses := match info.uses with
    | none => "-"
    | some entries => String.intercalate "," <| keys.map fun key =>
      match entries.lookup key with
      | none => "_"
      | some obj => toString obj
  let selections := match info.selections with
    | none => "-"
    | some entries => String.intercalate "," <| keys.map fun key =>
      match entries.lookup key with
      | none => "_"
      | some d => s!"{d.kind}/{d.receiver}/{d.object}/{d.pathRef}/{d.pathLength}/{d.indirect}"
  uses ++ ":" ++ selections

private def replay (info : Info) : List Int → Option (List String)
  | [] => some []
  | node :: identifier :: kind :: recv :: obj :: path :: len :: indir :: rest => do
    let data := SelectionData.mk kind.toNat recv.toNat obj.toNat path len.toNat (indir == 1)
    let next := checkerRecordSelection info node.toNat identifier.toNat data
    let tail ← replay next rest
    return showInfo next :: tail
  | _ => none

def main : IO Unit := runTuple fun row => do
  let use :: selection :: rest := row | throw (IO.userError "incomplete selection recording profile")
  let info : Info := ⟨if use == 1 then some [] else none, if selection == 1 then some [] else none⟩
  let some snapshots := replay info rest | throw (IO.userError "malformed selection recording input")
  return String.intercalate ";" snapshots
