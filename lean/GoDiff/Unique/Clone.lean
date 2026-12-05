import GoDiff.Math.Bits.Tuple
import GoLean.Unique.Clone

open GoLean.Unique

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!,digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [seed,a,b,selection] := row.map Int.toNat
    | throw (IO.userError "expected unique clone input")
  let cell := fun n => StringCell.mk ((List.range n).map fun i => (seed+17*i)%256) 1
  let old := #[cell a,cell b,cell a,cell b]
  let selected := (List.range 4).filter (fun i => selection.testBit i)
  let new := clone old selected 2
  let flags := (List.range 4).map fun i =>
    !(new[i]!.bytes.isEmpty) && new[i]!.storage != old[i]!.storage
  let output := new.toList.map (fun v => hex v.bytes)
  return String.intercalate "|" (output ++ flags.map toString ++ ["true","true","true"])
