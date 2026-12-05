import GoDiff.Math.Bits.Tuple
import GoLean.Hash.CRC32.Generic

open GoLean.Hash.CRC32

private def word (x : Int) : IO UInt32 := do
  return (← wordInput 32 x).toNat.toUInt32

private def byte (x : Int) : IO UInt8 := do
  return (← wordInput 8 x).toNat.toUInt8

private def kindCode : TableKind → Nat
  | .ieee => 1
  | .castagnoli => 2
  | .fresh => 0

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, p, i] =>
    let poly ← word p
    let index ← byte i
    let (kind, table) := makeTable poly
    return s!"{kindCode kind} {(simpleMakeTable poly index).toNat} {(table index).toNat}"
  | 1 :: present :: p :: w :: raw =>
    let poly ← word p
    let starting ← word w
    let bytes ← raw.mapM byte
    let table := if present == 0 then none else some (simpleMakeTable poly)
    return (simpleUpdate starting table bytes).elim "panic" (fun x => toString x.toNat)
  | _ => throw (IO.userError "expected table entry or update profile")
