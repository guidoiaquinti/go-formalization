import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerRecordCommaOk

open GoLean.Go.Types.CheckerRecordCommaOk

private def pairs : List Int → Option (List (Nat × Nat))
  | [] => some []
  | id :: pos :: rest => do
    let tail ← pairs rest
    return (id.toNat, pos.toNat) :: tail
  | _ => none

private def typeEntries : List Int → Option (List (Nat × TypeRecord))
  | [] => some []
  | id :: mode :: value :: ty :: rest => do
    let tail ← typeEntries rest
    return (id.toNat, ⟨mode.toNat, value.toNat, .scalar ty.toNat⟩) :: tail
  | _ => none

private def showType : RecordType → String
  | .scalar id => s!"s{id}"
  | .tuple a b p => s!"t{a}/{b}@{p}"

def main : IO Unit := runTuple fun row => do
  let enabled :: valid :: a :: b :: count :: rest := row | throw (IO.userError "incomplete comma-ok profile")
  let some nodes := pairs (rest.take (2*count.toNat)) | throw (IO.userError "invalid expression chain")
  let some entries := typeEntries (rest.drop (2*count.toNat)) | throw (IO.userError "invalid type entries")
  let input := if enabled == 1 then some entries else none
  let result := checkerRecordCommaOkTypes input (valid == 1) a.toNat b.toNat nodes
  return match result with
    | none => "-"
    | some records => String.intercalate "," <| records.map fun (id, e) =>
      s!"{id}:{e.mode}:{e.value}:{showType e.ty}"
