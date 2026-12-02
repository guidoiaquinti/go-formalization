import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.BlockEncrypt
import GoLean.Crypto.Internal.Fips140.Aes.EncryptBlock

open GoLean.Crypto.Internal.Fips140.Aes

private def unpack (n : Int) : List (BitVec 8) :=
  (List.range 16).map (fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (15 - i))))

private def render (bytes : List (BitVec 8)) : String :=
  toString (bytes.foldl (fun value b => value * 256 + b.toNat) 0)

def main : IO Unit := runTuple fun row => do
  match row with
  | [-1, srcLength, dstLength, overlap] =>
    let src := List.replicate srcLength.toNat (0 : BitVec 8)
    let dst := List.replicate dstLength.toNat (0 : BitVec 8)
    let (result, approved) := blockEncrypt (fun (_ : Unit) _ _ => ()) () dst src (overlap == 1)
    let (decrypted, decryptApproved) :=
      blockDecrypt (fun (_ : Unit) _ _ => ()) () dst src (overlap == 1)
    return match result, decrypted with
    | .error message, .error decryptMessage =>
      s!"{message}|{approved}|{decryptMessage}|{decryptApproved}"
    | _, _ => "unexpected backend call"
  | [keySize, input, cipher, suffix] =>
    let source := unpack input
    let dest := List.replicate 16 (0xa5 : BitVec 8) ++ List.replicate suffix.toNat 0xa5
    let backend := fun (size : Int) (dst src : List (BitVec 8)) =>
      if size = keySize ∧ src.take 16 = source then some (unpack cipher ++ dst.drop 16) else none
    let (result, approved) := encryptBlockInternal backend keySize dest source true
    let (checked, publicApproved) := blockEncrypt backend keySize dest source false
    let ciphertext := unpack cipher
    let inverse := fun (size : Int) (dst src : List (BitVec 8)) =>
      if size = keySize ∧ src.take 16 = ciphertext then some (source ++ dst.drop 16) else none
    let (decrypted, decryptApproved) := blockDecrypt inverse keySize dest ciphertext false
    return match result, checked, decrypted with
    | some bytes, .ok (some publicBytes), .ok (some plain) =>
      let encrypt := s!"{render bytes}|{approved}|{render publicBytes}|{publicApproved}"
      let rounds := keySize.toNat / 4 + 6
      let generic := fun size dst src => (false, backend size dst src)
      let assembly := fun observed size dst src =>
        (true, if observed = rounds then backend size dst src else none)
      let genericResult := encryptBlock false generic assembly keySize rounds keySize dest source
      let assemblyResult := encryptBlock true generic assembly keySize rounds keySize dest source
      let encryptMatched := genericResult == (false, some bytes) && assemblyResult == (true, some bytes)
      let genericDec := fun size dst src => (false, inverse size dst src)
      let assemblyDec := fun observed size dst src =>
        (true, if observed = rounds then inverse size dst src else none)
      let genericPlain := decryptBlock false genericDec assemblyDec keySize rounds keySize dest ciphertext
      let assemblyPlain := decryptBlock true genericDec assemblyDec keySize rounds keySize dest ciphertext
      let decryptMatched := genericPlain == (false, some plain) && assemblyPlain == (true, some plain)
      encrypt ++ s!"|{render plain}|{decryptApproved}|{encryptMatched}|{decryptMatched}"
    | _, _, _ => "unexpected backend arguments"
  | _ => throw (IO.userError "expected key size, plaintext, ciphertext and destination suffix length")
