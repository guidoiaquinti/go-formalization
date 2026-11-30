import GoDiff.Math.Bits.Tuple
import GoLean.Math.RandV2.RuntimeSource

open GoLean.Math.RandV2

private def replay (draw : ChaChaStream → BitVec 64 × ChaChaStream) :
    Nat → ChaChaStream → List (BitVec 64) × ChaChaStream
  | 0, state => ([], state)
  | n+1, state =>
      let (word, next) := draw state
      let (rest, final) := replay draw n next
      (word :: rest, final)

private def describe (draw : ChaChaStream → BitVec 64 × ChaChaStream) (n : Nat)
    (state : ChaChaStream) : String :=
  let (words, final) := replay draw n state
  let output := String.intercalate "," (words.map (toString ∘ BitVec.toNat))
  let snapshot := String.intercalate "," ((chaCha8MarshalBinary final).map (toString ∘ BitVec.toNat))
  output ++ "/" ++ snapshot

def main : IO Unit := runTuple fun row => do
  let [a,b,c,d,count] := row | throw (IO.userError "expected four seed words and a draw count")
  let initial := newChaCha8 ([a,b,c,d].map (BitVec.ofInt 64))
  return describe runtimeRand count.toNat initial ++ "|" ++
    describe runtimeSourceUint64 count.toNat initial
