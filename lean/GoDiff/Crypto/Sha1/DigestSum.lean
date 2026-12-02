import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.DigestSum

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  let length :: raw := row | throw (IO.userError "expected message length and bytes")
  let bytes := raw.map (fun v => BitVec.ofNat 8 v.toNat)
  let checksum := bytes.take 20
  let state : DigestResetState :=
    ⟨[0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0],
      List.replicate 64 0, length.toNat % 64, BitVec.ofNat 64 length.toNat⟩
  let input := bytes.drop 20
  let (result, receiver) := digestSum (fun _ => checksum) input state
  unless receiver.words == state.words && receiver.scratch == state.scratch &&
      receiver.buffered == state.buffered && receiver.length == state.length do
    throw (IO.userError "receiver changed")
  return String.intercalate "," (result.map (fun b => toString b.toNat))
