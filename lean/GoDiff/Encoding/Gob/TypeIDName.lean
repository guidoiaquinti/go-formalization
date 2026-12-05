import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.TypeIDName

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let id :: mode :: raw := row | throw (IO.userError "expected receiver ID, descriptor mode and name")
  let bytes ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  let table : List (Option Nat) := [some 0, if mode == 3 then none else some 1, some 2, some 3]
  let readName : Nat → Option (List UInt8)
    | 1 => if mode == 4 then none else some bytes
    | 2 => some [111, 116, 104, 101, 114]
    | 3 => some [116, 97, 105, 108]
    | _ => some [122, 101, 114, 111]
  return match gobNameForID table id readName with
    | none => "panic"
    | some name => "bytes" ++ String.join (name.map fun b => " " ++ toString b.toNat)
