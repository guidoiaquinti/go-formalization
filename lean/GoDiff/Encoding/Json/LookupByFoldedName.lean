import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.LookupByFoldedName

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let enabled :: raw := row | throw (IO.userError "expected map flag")
  let bytes (s : String) := s.toUTF8.data.toList.map UInt8.toNat
  let map : List (List Nat × Option (List Nat)) :=
    [(bytes "AB", some [4, 1]), (bytes "KΣ", some [7]), (bytes "�", some [8]),
     ([], some [9]), (bytes "EMPTY", some []), (bytes "NIL", none),
     (List.replicate 40 65, some [3])]
  let result := lookupByFoldedName (if enabled == 1 then map else []) (raw.map Int.toNat)
  return match result with
    | none => "nil"
    | some ids => "set:" ++ String.intercalate "," (ids.map toString)
