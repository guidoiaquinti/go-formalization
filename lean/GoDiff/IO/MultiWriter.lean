import GoDiff.Math.Bits.Tuple
import GoLean.IO.MultiWriter

open GoLean.IO

private def steps : List Int → List (Nat × Nat × Bool)
  | n :: err :: direct :: rest => (n.toNat, err.toNat, direct == 1) :: steps rest
  | _ => []

private def renderTrace (calls : List (Bool × List (BitVec 8))) : String :=
  String.intercalate ";" (calls.map fun (direct, bytes) =>
    (if direct then "s:" else "b:") ++
      String.intercalate "," (bytes.map fun byte => toString byte.toNat))

def main : IO Unit := runTuple fun row => do
  let mode :: len :: wire := row | throw (IO.userError "expected operation profile")
  if mode == 0 then
    let flat := multiWriter [wire.take len.toNat, wire.drop len.toNat]
    return String.intercalate " " ("writers" :: flat.map toString)
  let raw := if mode == 2 then wire.take len.toNat else List.replicate len.toNat 0
  let bytes ← raw.mapM (wordInput 8)
  let script := steps (if mode == 2 then wire.drop len.toNat else wire)
  let response n err (seen : List (BitVec 8)) :=
    if seen = bytes then (n, err) else (0, 4)
  let writes := script.map fun (n, err, _) => response n err
  let strings := script.map fun (n, err, direct) =>
    if direct then (some (response n err), fun _ => (0, 3))
    else (none, response n err)
  if mode == 2 then
    let (n, err, calls) := multiWriterWriteTrace bytes writes
    let (sn, serr, scalls) := multiWriterWriteStringTrace bytes strings
    return s!"{n} {err} | {sn} {serr} | {renderTrace calls} | {renderTrace scalls}"
  let (n, err) := multiWriterWrite len.toNat (script.map fun (n, err, _) => (n, err))
  let (sn, serr) := multiWriterWriteString bytes strings
  return s!"{n} {err} | {sn} {serr}"
