import GoDiff.Math.Bits.Tuple
import GoLean.Math.RandV2.ChaChaUnmarshal

open GoLean.Math.RandV2

private def describe (bytes : List (BitVec 8)) : String :=
  String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

def main : IO Unit := runTuple fun row => do
  let a :: b :: c :: d :: readCount :: raw := row |
    throw (IO.userError "expected initial seed, pending read count and serialized bytes")
  let initial := (chaCha8Read (newChaCha8 ([a,b,c,d].map (BitVec.ofInt 64))) readCount.toNat).2
  let (status, state) := chaCha8UnmarshalBinary initial (raw.map (BitVec.ofInt 8))
  let label := match status with
    | .ok => "ok"
    | .bufferError => "buffer-error"
    | .stateError => "state-error"
    | .boundsPanic => "panic"
  let (word, after) := chaCha8Uint64 state
  let (bytes, _) := chaCha8Read after 11
  return s!"{label}|{describe (chaCha8MarshalBinary state)}|{word.toNat}|{describe bytes}"
