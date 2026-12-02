import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.CounterNonceSize

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [-1] => pure none
    | [profile] => pure (some profile)
    | _ => throw (IO.userError "expected one counter-nonce receiver profile")
  let counter := s!"{counterNonceSize receiver}|{counterNonceOverhead receiver}"
  let xorCounter := s!"{xorCounterNonceSize receiver}|{xorCounterNonceOverhead receiver}"
  return s!"{counter}|{xorCounter}"
