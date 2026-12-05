import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.SourceUint64

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  let [tap, feed, a, b, marker] := row | throw (IO.userError "incomplete rngSource.Uint64 profile")
  if tap < 0 then
    return if (rngSourceUint64 none).isNone then "panic" else "unexpected success"
  let nextTap := (tap.toNat + 606) % 607
  let nextFeed := (feed.toNat + 606) % 607
  let sentinel := (nextFeed + 1) % 607
  let vector := ((List.replicate 607 (0 : BitVec 64)).set sentinel (BitVec.ofInt 64 marker)).set
    nextTap (BitVec.ofInt 64 a) |>.set nextFeed (BitVec.ofInt 64 b)
  let some (result, state) := rngSourceUint64 (some ⟨tap.toNat, feed.toNat, vector⟩)
    | throw (IO.userError "valid state panicked")
  let cell (index : Nat) := (state.vector[index]?.getD 0).toNat
  return s!"{result.toNat}:{state.tap}:{state.feed}:{state.vector.length}:{cell nextTap}:{cell nextFeed}:{cell sentinel}"
