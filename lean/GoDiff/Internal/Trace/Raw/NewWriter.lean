import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.NewWriter

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let [n, count, failed] := row | throw (IO.userError "expected version, count, and error flag")
  let v ← wordInput 32 n
  let expected := "go 1." ++ toString n ++ " trace" ++ String.ofList [Char.ofNat 0, Char.ofNat 0, Char.ofNat 0]
  let write := fun (header : String) => (count.toNat, if header == expected then failed != 0 else failed == 0)
  let specs := fun (version : BitVec 32) => if [22, 23, 25, 26].contains version.toNat then some version.toNat else none
  let ((stored, table, buffer), err) := newWriter v write specs
  return s!"{stored.toNat} {table.getD 0} {buffer} {err}"
