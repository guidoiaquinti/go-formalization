import GoLean.Html.Template.DiagnosticsAndTruth
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.DiagnosticsAndTruth

private def encode (bytes : Bytes) : String := String.intercalate "," (bytes.map toString)

private def truth (kind variant : Nat) : TruthValue :=
  if kind == 0 then .absent else if kind ≤ 4 then .collection (variant/2)
  else if kind == 5 then .boolean (variant % 2 == 1)
  else if 10 ≤ kind && kind ≤ 13 then .pointer (variant < 2)
  else if kind == 25 then .structureValue else .numeric (variant < 2)

def main : IO Unit := runTuple fun row => do
  let kind :: variant :: code :: line :: number :: hasNode :: fmtType :: nameLen ::
      prefixLen :: descLen :: suffixLen :: raw := row | throw (IO.userError "expected diagnostic row")
  let bytes := raw.map Int.toNat
  let name := bytes.take nameLen.toNat
  let bytes := bytes.drop nameLen.toNat
  let before := bytes.take prefixLen.toNat
  let bytes := bytes.drop prefixLen.toNat
  let desc := bytes.take descLen.toNat
  let bytes := bytes.drop descLen.toNat
  let suffix := bytes.take suffixLen.toNat
  let treeName := bytes.drop suffixLen.toNat
  let node : Option Location := if hasNode == 1 then some ⟨treeName, before ++ [123,123]⟩ else none
  let input := errorString ⟨code, node, name, line, desc⟩
  let chunks : List FormatChunk := match fmtType.toNat with
    | 0 => [.string desc]
    | 1 => [.string desc, .literal [32,60], .decimal number, .literal [62,32], .percent, .literal [32], .string suffix]
    | 2 => [.decimal number, .literal [58], .string suffix, .string desc]
    | _ => [.percent, .percent, .string suffix]
  let output := errorf code node line chunks
  let (value, ok) := isTrue (truth kind.toNat variant.toNat)
  return String.intercalate "|" [
    encode input, encode (errorString output), toString output.code, toString output.line,
    encode output.name, encode output.description, toString value, toString ok]
