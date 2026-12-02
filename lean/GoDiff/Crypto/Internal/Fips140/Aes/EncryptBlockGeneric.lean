import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.EncryptBlockGeneric

open GoLean.Crypto.Internal.Fips140.Aes

private def render (block : Array (BitVec 32)) : String :=
  String.intercalate " " (block.toList.map (fun word => toString word.toNat))

def main : IO Unit := runTuple fun row => do
  let words ← row.mapM (wordInput 32)
  let plaintext := (words.take 4).toArray
  let ciphertext := ((words.drop 4).take 4).toArray
  let key := (words.drop 8).toArray
  if ![4, 6, 8].contains key.size then
    throw (IO.userError "expected plaintext, ciphertext and AES key words")
  let rounds := key.size + 6
  let (enc, dec) := expandKeyGeneric rounds key
  let encrypted := encryptBlockGeneric rounds enc plaintext
  let stored := enc.map GoLean.Math.Bits.reverseBytes32
  if encryptBlockAsm rounds stored plaintext != encrypted then
    throw (IO.userError "assembly-shaped encryption differs")
  let decrypted := decryptBlockGeneric rounds dec ciphertext
  let storedDec := dec.map GoLean.Math.Bits.reverseBytes32
  if decryptBlockAsm rounds storedDec ciphertext != decrypted then
    throw (IO.userError "assembly-shaped decryption differs")
  return s!"{render encrypted}|{render decrypted}"
