import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Hex.Dump

open GoLean.Encoding.Hex

private def renderBytes (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def render (result : DumpResult) (observeRight : Bool) : String :=
  let s := result.state
  let right := if observeRight then renderBytes s.right else ""
  s!"{result.count}|{result.error}|{s.total}|{s.used}|{s.closed}|{right}|{String.intercalate ";" (result.calls.map renderBytes)}"

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: raw => return renderBytes (dump (raw.map Int.toNat))
  | [1, writer] =>
    let (first, next) := dumper writer.toNat 0
    let second := (dumper writer.toNat next).1
    let separate := first.identity != second.identity
    return s!"{first.writer}|{first.state.total}|{first.state.used}|{first.state.closed}|{separate}|{renderBytes first.rightScratch}|{renderBytes first.byteScratch}|{first.writerCalls.length}"
  | mode :: closed :: total :: fail :: used :: raw =>
    let bytes := raw.map Int.toNat
    let state : DumpState := ⟨total.toNat, used.toNat, bytes.take used.toNat, closed != 0⟩
    if mode == 2 then return render (dumperWrite state (bytes.drop used.toNat) fail.toNat) true
    if mode == 3 then return render (dumperClose state fail.toNat) false
    throw (IO.userError "invalid dump operation")
  | _ => throw (IO.userError "invalid dump profile")
