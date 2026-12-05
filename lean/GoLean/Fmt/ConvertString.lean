import GoLean.Fmt.ScannerBase
import GoLean.Fmt.ScannerToken
import GoLean.Fmt.ScanHex
import GoLean.Fmt.QuotedString

namespace GoLean.Fmt

private def convertBytes (text : String) : List Nat :=
  text.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 fmt/scan.go:824–840. A formatted-scan reader uses
newline-as-error mode and starts with an empty token. -/
def ssConvertString (input : List Nat) (verb : Int) (limit : Nat) :
    Except (List Nat) (List Nat) := do
  let _ ← ssOkVerb verb (convertBytes "svqxX") (convertBytes "string")
  let (failed, skipped, rest, eof) := ssSkipSpace input false false false limit
  if failed then throw (convertBytes "unexpected newline")
  if eof || skipped ≥ limit then throw (convertBytes "EOF")
  let remaining := limit-skipped
  if verb == 113 then
    let (tag, result, _) := ssQuotedString rest [] remaining
    match tag with
    | 0 => return result
    | 2 => throw (convertBytes "unexpected EOF")
    | 3 => throw (convertBytes "expected quoted string")
    | _ => throw (convertBytes "invalid syntax")
  else if verb == 120 || verb == 88 then
    let (tag, result, _) := ssHexString ⟨rest, remaining, 0, false⟩ []
    match tag with
    | 0 => return result
    | 2 => throw (convertBytes "unexpected EOF")
    | 3 => throw (convertBytes "illegal hex digit")
    | _ => throw (convertBytes "no hex data for %x string")
  else
    let (_, _, token, _, _) := ssToken rest [] remaining true false false false
      (fun r => scanNotSpace r)
    return token

theorem ssConvertString_limit (input : List Nat) :
    ssConvertString input 115 0 = .error (convertBytes "EOF") := rfl

end GoLean.Fmt
