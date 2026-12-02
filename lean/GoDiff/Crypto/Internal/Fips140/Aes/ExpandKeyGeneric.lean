import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.ExpandKeyAsm

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  let key ← row.mapM (wordInput 32)
  if ![4, 6, 8].contains key.length then
    throw (IO.userError "expected four, six, or eight AES key words")
  let direct := expandKeyGeneric (key.length + 6) key.toArray
  let (rounds, initialized) := newBlockExpanded 7 (4 * key.length) key.toArray
  if initialized != direct then
    throw (IO.userError "constructor and direct schedules differ")
  let assembly := fun rounds key =>
    let (enc, dec) := expandKeyAsm rounds key true
    (enc, dec.getD #[])
  let generic := newBlock false assembly 0 (4 * key.length) key.toArray
  let accelerated := newBlock true assembly 0 (4 * key.length) key.toArray
  if generic != (rounds, initialized) ||
      (accelerated.1, reverseScheduleBytes accelerated.2) != (rounds, initialized) then
    throw (IO.userError "newBlock returned incorrect rounds or schedules")
  let words := (initialized.1.toList ++ initialized.2.toList).map (fun word => toString word.toNat)
  return String.intercalate " " (toString rounds :: words)
