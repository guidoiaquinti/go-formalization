import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ReorderObjectsFromDecoder

open GoLean.Encoding.Json

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

def main : IO Unit := runTuple fun row => do
  let [mode, length, boxed] := row | throw (IO.userError "expected reorder scenario")
  let members : List ObjectMemberBytes :=
    if mode == 0 then [⟨[97], [32], bytes "\"a\":true"⟩, ⟨[98], [44, 9], bytes "\"b\":null"⟩]
    else if mode == 1 then [⟨[98], [32], bytes "\"b\":null"⟩, ⟨[97], [44, 9], bytes "\"a\":true"⟩]
    else if mode == 2 then [⟨[97], [32], bytes "\"a\":true"⟩, ⟨[97], [44, 9], bytes "\"a\":true"⟩]
    else []
  let (endOffset, scratch, raw) := reorderObjectsFromDecoder
    (5 + boxed.toNat) length.toNat members [32]
  let output := if boxed == 1 then [91] ++ raw ++ [93] else raw
  return s!"{endOffset + boxed.toNat}|{scratch}|{String.ofList (output.map Char.ofNat)}"
