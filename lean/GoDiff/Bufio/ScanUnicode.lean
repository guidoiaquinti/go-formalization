import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ScanUnicode

open GoLean.Bufio

private def render (result : UnicodeSplit) : String :=
  match result with
  | .error _ => "panic"
  | .ok (n, .none) => s!"{n} nil"
  | .ok (n, .replacement) => s!"{n} replacement"
  | .ok (n, .borrowed offset width) => s!"{n} {offset} {width}"

def main : IO Unit := runTuple fun row => do
  let eof :: scalar :: data := row
    | throw (IO.userError "expected EOF, Unicode scalar and input bytes")
  let s : ScanSlice := ⟨some (data.map Int.toNat), data.length⟩
  let space := if scanIsSpace scalar then 1 else 0
  return s!"{render (scanRunes s (eof == 1))} | {render (scanWords s (eof == 1))} | {space}"
