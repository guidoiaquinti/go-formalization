import GoLean.Html.Template.ScriptValue
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.ScriptValue

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

def main : IO Unit := runTuple fun row => do
  let mode :: number :: raw := row | throw (IO.userError "expected JavaScript value")
  let data ← raw.mapM fun b => (·.toNat) <$> wordInput 8 b
  let value := match mode with
    | 0 => Argument.text data
    | 1 => .script data
    | 2 => .scriptString data
    | 3 => .number number
    | 4 => .boolean (number % 2 == 1)
    | 5 => .null
    | 6 => .text (data ++ [32,43])
    | 7 => .marshaled (.error (ascii "json: error calling MarshalJSON for type *template.scriptValueFailure: " ++ data))
    | 8 => .marshaled (.ok (if number % 2 == 0 then ascii "true" else ascii "[1,2]"))
    | 9 => .text data
    | _ => .text []
  return String.intercalate "," ((jsValEscaper value).map toString)
