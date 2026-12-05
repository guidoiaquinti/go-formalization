import GoDiff.Math.Bits.Tuple
import GoLean.Hash.CRC32.TableBuild

open GoLean.Hash.CRC32

def main : IO Unit := runTuple fun row => do
  let [present, p, initial] := row
    | throw (IO.userError "expected destination presence, polynomial and old value")
  let poly := (← wordInput 32 p).toNat.toUInt32
  let old := (← wordInput 32 initial).toNat.toUInt32
  let destination := if present == 0 then none else some (fun _ => old)
  let some populated := simplePopulateTable poly destination | return "panic"
  let slicing := slicingMakeTable poly
  let indices := List.finRange 256
  let flat := (List.finRange 8).flatMap fun layer =>
    indices.map fun i => toString (slicing layer i.val.toUInt8).toNat
  let entries := indices.map fun i => toString (populated i.val.toUInt8).toNat
  return String.intercalate " " (entries ++ flat)
