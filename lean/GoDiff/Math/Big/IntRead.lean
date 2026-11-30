import GoLean.Math.Big.IntRead
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntRead

private def wire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def result (r : Int × String) : String :=
  s!"{r.1}:{wire (r.2.toUTF8.data.toList.map UInt8.toNat)}"

def main : IO Unit := runTuple fun row => do
  let initial :: verb :: raw := row | throw (IO.userError "expected initial integer, verb and ASCII input")
  let bytes := raw.map Int.toNat
  let s := scan initial verb.toNat bytes
  return s!"{result (s.value, s.error)}:{wire s.remaining}|{result (unmarshalText initial bytes)}|{result (unmarshalJSON initial bytes)}"
