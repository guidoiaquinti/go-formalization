import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ReorderObjects
import GoLean.Encoding.Json.Wire.StringRead

open GoLean.Encoding.Json

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

def main : IO Unit := runTuple fun row => do
  let [mode, firstWhitespace, secondWhitespace, firstValue, secondValue, boxed] := row
    | throw (IO.userError "expected reorder fixture")
  let (first, second) := match mode with
    | 0 => ("\"b\"", "\"a\"")
    | 1 => ("\"a\"", "\"b\"")
    | 2 => ("\"\"", "\"😀\"")
    | 3 => ("\"a\"", "\"\\u0061\"")
    | _ => ("\"a\"", "\"a\"")
  let spaces := #["", " ", "\t", "\r\n"]
  let values := #["true", "false", "null", "[false]"]
  let make (raw lead : String) (v : Int) : ObjectMemberBytes :=
    ⟨(Wire.StringRead.appendUnquote [] (bytes raw)).1,
      bytes lead, bytes (raw ++ ":" ++ values[v.toNat]!)⟩
  let body := reorderObjectMembers [
    make first spaces[firstWhitespace.toNat]! firstValue,
    make second ("," ++ spaces[secondWhitespace.toNat]!) secondValue]
  let obj := [123] ++ body ++ [32, 125]
  let result := if boxed == 1 then [91] ++ obj ++ [93] else obj
  return String.intercalate "," (result.map toString)
