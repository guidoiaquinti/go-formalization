import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ParseFieldOptions

open GoLean.Encoding.Json

private def text (bytes : List Nat) : String :=
  String.fromUTF8! ⟨(bytes.map UInt8.ofNat).toArray⟩

def main : IO Unit := runTuple fun row => do
  let exported :: anonymous :: tagged :: raw := row | throw (IO.userError "expected field profile")
  let field := [70, 105, 101, 108, 100]
  let tag := if tagged == 1 then some (raw.map Int.toNat) else none
  let out := parseFieldOptions field (exported == 1) (anonymous == 1) tag
  return s!"{text out.name}|{text out.quoted}|{out.hasName}|{out.escape}|{out.casing}|{out.flags}|{text out.format}|{out.ignored}|{out.invalid}"
