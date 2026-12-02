import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.DigestUnmarshalBinary

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  let _ :: raw := row | throw (IO.userError "expected input length")
  let initial : DigestResetState := ⟨[1, 2, 3, 4, 5], List.replicate 64 85, 7, 7⟩
  let (state, status) := digestUnmarshalBinary initial (raw.map fun n => BitVec.ofNat 8 n.toNat)
  let words := String.intercalate "," (state.words.map (fun x => toString x.toNat))
  let scratch := String.intercalate "," (state.scratch.map (fun x => toString x.toNat))
  return s!"{status}|{words}|{state.buffered}|{state.length.toNat}|{scratch}"
