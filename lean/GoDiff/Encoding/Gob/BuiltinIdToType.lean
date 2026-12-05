import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.BuiltinIdToType

open GoLean.Encoding.Gob

def main : IO Unit := do
  let snapshot ← (← IO.getStdin).getLine
  let some words := (snapshot.trimAscii.toString.splitOn " ").mapM String.toInt?
    | throw (IO.userError "expected builtin registry identities")
  unless words.length = 64 do
    throw (IO.userError "expected 64 builtin registry slots")
  let table := words.toArray.map fun word => if word < 0 then none else some word.toNat
  runTuple fun row => do
    let [id] := row | throw (IO.userError "expected one builtin ID")
    return (gobBuiltinIdToType table id).map toString |>.getD "-1"
