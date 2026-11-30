import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Wire.Lexical

open GoLean.Encoding.Json.Wire

private def showBytes (bytes : List Nat) := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let width :: suffix :: flags :: incoming :: raw := row |
    throw (IO.userError "expected word width, suffix, flags and input bytes")
  let bytes := raw.map Int.toNat
  let flags := (BitVec.ofInt width.toNat flags).toNat
  return s!"{showBytes (trimSuffixWhitespace bytes)}|{consumeWhitespace bytes}|{hasSuffixByte bytes suffix.toNat}|{showBytes (trimSuffixByte bytes suffix.toNat)}|{consumeNull bytes}|{consumeFalse bytes}|{consumeTrue bytes}|{consumeSimpleString bytes}|{needEscape bytes}|{joinValueFlags width.toNat flags incoming.toNat}|{isVerbatim flags}|{isCanonical flags}"
