import GoLean.Encoding.Json.Wire.QuotedText
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.Wire.QuotedText

private def wire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let byte :: rawWord :: rune :: html :: js :: allow :: prefixLength :: hexLength :: rest := row
    | throw (IO.userError "expected JSON quoted text fixture")
  let raw := rest.map Int.toNat
  let dst := raw.take prefixLength.toNat
  let hex := (raw.drop prefixLength.toNat).take hexLength.toNat
  let input := raw.drop (prefixLength.toNat + hexLength.toNat)
  let word ← wordInput 16 rawWord
  let q := appendQuote dst input (html != 0) (js != 0) (allow != 0)
  let p := textAppendQuote dst input
  return String.intercalate "|" [
    (parseHexUint16 hex).map toString |>.getD "-",
    toString (hasEscapedUTF16Prefix hex false), toString (hasEscapedUTF16Prefix hex true),
    wire (appendEscapedUTF16 dst word), wire (appendEscapedASCII dst (BitVec.ofNat 8 byte.toNat)),
    wire (appendEscapedUnicode dst rune),
    s!"{q.2}:{wire q.1}", s!"{p.2 == .syntacticInvalidUTF8}:{wire p.1}"]
