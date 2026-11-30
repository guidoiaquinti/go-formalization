import GoLean.Html.Template.Escapers
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.Escapers

private def parse : Nat → List Int → IO (List Arg)
  | 0, _ => pure []
  | _, [] => pure []
  | fuel + 1, tag :: number :: length :: tail => do
    let data ← (tail.take length.toNat).mapM fun byte => (·.toNat) <$> wordInput 8 byte
    let arg ← match tag with
      | 0 => pure (.text data)
      | 1 => pure (.number number)
      | 2 => pure (.boolean (number == 1))
      | 3 => pure .missing
      | 4 => pure (.textPointer data)
      | 5 => pure .nilPointer
      | 6 => pure (.stringer data)
      | 7 => pure .panickingStringer
      | _ => throw (IO.userError "invalid argument kind")
    return arg :: (← parse fuel (tail.drop length.toNat))
  | _, _ => throw (IO.userError "expected typed argument")

private def encode (bytes : List Nat) : String :=
  "x" ++ String.ofList (bytes.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

private def kind : Arg → Nat
  | .text _ => 0
  | .number _ => 1
  | .boolean _ => 2
  | .missing => 3
  | .textPointer _ => 4
  | .nilPointer => 5
  | .stringer _ => 6
  | .panickingStringer => 7

def main : IO Unit := runTuple fun row => do
  let flag :: data := row | throw (IO.userError "expected row marker")
  if flag != 0 then throw (IO.userError "unexpected row marker")
  let args ← parse data.length data
  let evaluated := evaluateArgs args
  return String.intercalate "|" [
    encode (htmlEscaper args), encode (jsEscaper args), encode (urlQueryEscaper args),
    String.intercalate "," (evaluated.args.map fun a => toString (kind a)),
    String.intercalate "," (evaluated.stringerCalls.map toString)
  ]
