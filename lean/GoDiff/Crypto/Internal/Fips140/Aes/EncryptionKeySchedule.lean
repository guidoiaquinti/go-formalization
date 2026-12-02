import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.EncryptionKeySchedule

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  let (width, rounds) ← match row with
    | [0] => pure (64, none)
    | [1, rounds, width] => pure (width.toNat, some rounds)
    | _ => throw (IO.userError "expected AES schedule profile")
  let words := (List.range 60).map (fun i => BitVec.ofNat 32 (i+1))
  return match encryptionKeySchedule width rounds words with
    | none => "panic"
    | some [] => "empty"
    | some view => String.join (view.map (fun word => toString word.toNat ++ ","))
