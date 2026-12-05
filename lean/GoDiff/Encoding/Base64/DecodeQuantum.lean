import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base64.DecodeQuantum

open GoLean.Encoding.Base64

def main : IO Unit := runTuple fun row => do
  let variant :: offset :: source := row
    | throw (IO.userError "expected variant, offset and source bytes")
  let alphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".toList.map Char.toNat
  let lookup := fun b => alphabet.idxOf? b
  let pad := if variant == 1 || variant == 3 then none else some 61
  let strict := variant == 2 || variant == 3
  let result := decodeQuantum lookup pad strict (source.map Int.toNat) offset.toNat
  let bytes := (List.range 3).map fun i =>
    ((result.written.find? fun entry => entry.1 == i).map Prod.snd).getD 165
  let fields := [toString result.next, toString result.count,
    result.failure.elim "-" toString] ++ bytes.map toString
  return String.intercalate " " fields
