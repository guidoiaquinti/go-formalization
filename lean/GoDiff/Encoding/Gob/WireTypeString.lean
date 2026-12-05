import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.WireTypeString

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let receiver : Option WireTypeDisplayNames ← match row with
    | [-1] => pure none
    | [profile, mask] =>
      let name := fun i =>
        if !mask.toNat.testBit i then none
        else
          let label := s!"field{i}"
          some (if profile = 0 then label.toUTF8.data.toList
            else if profile = 1 then []
            else if profile = 2 then (label ++ " 節").toUTF8.data.toList ++ [0, 255]
            else "unknown type".toUTF8.data.toList)
      pure (some ⟨name 0, name 1, name 2, name 3, name 4, name 5, name 6⟩)
    | _ => throw (IO.userError "expected nil receiver or wire type name profile")
  return "bytes" ++ String.join ((wireTypeString receiver).map fun b => " " ++ toString b.toNat)
