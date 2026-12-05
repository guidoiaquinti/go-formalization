import GoDiff.Math.Bits.Tuple
import GoLean.Mime.QuotedPrintable.Write

open GoLean.Mime.QuotedPrintable

private def render (bytes : List (BitVec 8)) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map (fun b => toString b.toNat))

private def report (state : WriteState) (count : Nat) (failed : Bool) : String :=
  String.intercalate " / " ([s!"{count} {failed} {state.buffer.cr} {render state.buffer.line}"] ++
    state.calls.map render)

def main : IO Unit := runTuple fun row => do
  let failAt :: binary :: split :: bytes := row
    | throw (IO.userError "expected failure index, binary flag, split and data")
  let bytes ← bytes.mapM (wordInput 8)
  let writer := fun i (_ : List (BitVec 8)) => Int.ofNat i == failAt
  let initial : WriteState := ⟨{newWriter with binary := binary != 0},[]⟩
  let (plain, plainFailed) := writePlain writer initial bytes
  let (first,n,firstFailed) := write writer initial (bytes.take split.toNat)
  let post := if firstFailed then "skip" else
    let (second,m,failed) := write writer first (bytes.drop split.toNat)
    report second m failed
  return s!"{report plain 0 plainFailed} | {report first n firstFailed} | {post}"
