import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.WriterSmall

open GoLean.Bufio

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def render (count : Nat) (state : SmallWriter) : String :=
  let calls := state.calls.map fun (isString, data) =>
    (if isString then "s" else "w") ++ bytes data
  s!"{count} {state.error} {bytes state.data} {String.intercalate "," calls}"

def main : IO Unit := runTuple fun row => do
  let size :: count :: sticky :: stringWriter :: value :: rune :: plans := row
    | throw (IO.userError "expected writer fixture")
  let s : SmallWriter :=
    ⟨size.toNat, List.range count.toNat, sticky.toNat, plans.map Int.toNat, stringWriter = 1, []⟩
  let (offset, length, capacity) := writerAvailableBuffer s
  let (written, afterRune) := writerWriteRune s rune
  return String.intercalate " | " [
    s!"{offset} {length} {capacity}", render 0 (writerFlush s),
    render 0 (writerWriteByte s value.toNat), render written afterRune]
