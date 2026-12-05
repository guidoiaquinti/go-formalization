import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScannerRune

open GoLean.Fmt

private def fields (state : RuneState) : List String :=
  [toString state.count, toString state.atEOF, toString state.reads, toString state.unreads]

def main : IO Unit := runTuple fun row => do
  let count :: limit :: flags :: rune :: width :: error :: bytes := row
    | throw (IO.userError "expected fmt rune transition")
  let state : RuneState := ⟨count, limit, flags.toNat.testBit 0, flags.toNat.testBit 1, 0, 0⟩
  let reply : RuneReply := ⟨rune, width.toNat, error.toNat⟩
  let (result, readState) := ssReadRune state reply
  let (get, getPanic, getState) := ssGetRune state reply
  let (must, mustPanic, mustState) := ssMustReadRune state reply
  let (checkPanic, checkState) := ssNotEOF state reply
  let allowed := bytes.map Int.toNat
  let token := [58]
  let (peek, peekPanic, peekState) := ssPeek state reply allowed
  let tokenFields := fun (result : Bool × Nat × RuneState × List Nat) =>
    let (ok, panic, next, bytes) := result
    let digits := "0123456789abcdef".toList.toArray
    let hex := String.ofList (bytes.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
    [toString ok, toString panic] ++ fields next ++ [hex]
  let snapshots := [
    [toString result.rune, toString result.width, toString result.error] ++ fields readState,
    fields (ssUnreadRune state), [toString get, toString getPanic] ++ fields getState,
    [toString must, toString mustPanic] ++ fields mustState,
    [toString checkPanic] ++ fields checkState,
    tokenFields (ssConsume state reply allowed false token),
    tokenFields (ssConsume state reply allowed true token),
    [toString peek, toString peekPanic] ++ fields peekState ++ ["3a"],
    tokenFields (ssAccept state reply allowed token)]
  return String.intercalate "|" (snapshots.map (String.intercalate ","))
