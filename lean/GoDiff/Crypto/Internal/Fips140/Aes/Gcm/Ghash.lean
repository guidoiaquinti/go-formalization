import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.Ghash

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def unpack : List Int → List (List (BitVec 8))
  | size :: word :: rest =>
    let len := size.toNat
    let input := (List.range len).map (fun i => BitVec.ofNat 8 (word.toNat >>> (8 * (len - 1 - i))))
    input :: unpack rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  match row with
  | key :: alias :: rest =>
    let h ← wordInput 128 key
    let inputs := unpack rest
    let (wrapped, approved) := ghashPublic h inputs
    let direct := if alias == 1 then ghash h true inputs else wrapped
    return s!"{direct.toNat}|{wrapped.toNat}|{approved}"
  | _ => throw (IO.userError "expected GHASH key, alias flag and input slices")
