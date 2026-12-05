import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.TokenText

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let start :: stop :: seed :: length :: saved := row
    | throw (IO.userError "expected scanner token text state")
  let source := ((List.range length.toNat).map fun i => (seed.toNat + 17*i) % 256).toArray
  let (text, s) := tokenText source ⟨start, stop, saved.map Int.toNat⟩
  let digits := "0123456789abcdef".toList.toArray
  let hex := fun data : List Nat =>
    String.ofList (data.flatMap fun b => [digits[b/16]!, digits[b%16]!])
  return s!"{s.start} {s.stop} {hex text}|{hex s.saved}"
