import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ErrorClasses

open GoLean.Encoding.Json.ErrorClasses

private def kinds : List ErrorKind := [
  .nilError, .directEOF, .unexpectedEOF, .wrappedEOF, .semantic, .syntactic, .ioError,
  .wrappedSemantic, .wrappedSyntactic, .wrappedIO, .unsupported, .wrappedUnsupported, .ordinary,
  .typedNilSemantic, .typedNilSyntactic]

private def bit (b : Bool) : String := if b then "1" else "0"

def main : IO Unit := runTuple fun row => do
  let code :: legacy :: what := row | throw (IO.userError "expected error kind, legacy flag and message bytes")
  let kind := kinds[code.toNat % kinds.length]?.getD .ordinary
  let rewritten := toUnexpectedEOF kind != kind
  let wrapped := match wrapErrUnsupported kind (what.map Int.toNat) with
    | .keep => "="
    | .nilPointer => "nil pointer"
    | .replace message => String.intercalate "," (message.map toString)
  return String.intercalate "|" [
    bit (isSemanticError kind), bit (isSyntacticError kind),
    bit (isFatalError kind (legacy != 0)), bit rewritten, wrapped]
