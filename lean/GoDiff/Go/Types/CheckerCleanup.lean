import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerCleanup

open GoLean.Go.Types.CheckerCleanup

private def instructions : Nat → List Int → IO (List (List Nat))
  | 0, [] => pure []
  | n+1, len :: raw => do
    if len < 0 || raw.length < len.toNat then throw (IO.userError "bad appended count")
    return (raw.take len.toNat |>.map Int.toNat) :: (← instructions n (raw.drop len.toNat))
  | _, _ => throw (IO.userError "incomplete cleaner instruction list")

def main : IO Unit := runTuple fun row => do
  let count :: initial :: raw := row | throw (IO.userError "expected cleaner graph")
  if initial < 0 || raw.length < initial.toNat then throw (IO.userError "bad initial queue")
  let queue := raw.take initial.toNat |>.map Int.toNat
  let graph ← instructions count.toNat (raw.drop initial.toNat)
  let result := cleanup (fun id => graph[id]?.getD []) count.toNat queue
  let state := if result.pending.isNone then "nil" else "pending"
  return state ++ ":" ++ String.intercalate "," (result.calls.map toString)
