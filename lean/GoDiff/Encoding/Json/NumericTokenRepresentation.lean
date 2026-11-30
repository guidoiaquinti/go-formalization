import GoLean.Encoding.Json.NumericTokenRepresentation
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json
open NumericTokenRepresentation

private def encode (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def showToken (t : ValueTokens.Token) : String :=
  match t.raw with
  | some r => s!"raw:{r.global}:{encode r.bytes}:{r.bytes.length}"
  | none => s!"typed:{encode t.text}:{t.word.toNat}"

def main : IO Unit := runTuple fun row => do
  let wide :: narrow :: raw := row | throw (IO.userError "expected numeric token representation row")
  let wide ← wordInput 64 wide
  let narrow ← wordInput 32 narrow
  let bytes ← raw.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  return String.intercalate "|" [showToken (rawToken bytes), showToken (floatToken wide),
    showToken (float32Token narrow), toString (f64toi64 wide), toString (f64tou64 wide)]
