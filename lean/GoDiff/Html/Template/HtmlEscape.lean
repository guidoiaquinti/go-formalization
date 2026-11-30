import GoLean.Html.Template.HtmlEscape
import GoLean.Html.Template.JSEscape
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template

private def chunk (bytes : List Nat) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let 0 :: bytes := row | throw (IO.userError "missing row marker")
  let raw ← bytes.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let encode (trace : List (List Nat)) (output : List Nat) :=
    String.intercalate " " (toString trace.length :: (trace.map chunk ++ [chunk output]))
  return encode (htmlEscapeWrites raw) (htmlEscapeString raw) ++ "|" ++
    encode (jsEscapeWrites raw) (jsEscapeString raw)
