import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.CBCEncrypterCryptBlocks
import GoLean.Crypto.Internal.Fips140.Aes.CryptBlocksDecGeneric

open GoLean.Crypto.Internal.Fips140.Aes

private def pairs : List Int → List (BitVec 128 × BitVec 128)
  | src :: dst :: tail => (BitVec.ofNat 128 src.toNat, BitVec.ofNat 128 dst.toNat) :: pairs tail
  | _ => []

private def render (blocks : List (BitVec 128)) (nextIV : BitVec 128) : String :=
  String.intercalate " " ((nextIV :: blocks).map (fun word => toString word.toNat))

private def renderDecryption : Except String (List (BitVec 128) × BitVec 128) → String
  | .error outcome => outcome
  | .ok (blocks, nextIV) => render blocks nextIV

private def renderValidation
    (result : Except String (List (BitVec 128) × Option (BitVec 128)) × CBCIndicator) : String :=
  let outcome := match result.1 with
    | .ok _ => "ok"
    | .error error => error
  s!"{outcome}|{result.2 == .approved}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [-1, srcLen, dstLen, overlap] =>
    let enc := cbcEncrypterCryptBlocks some none [] srcLen.toNat dstLen.toNat (overlap == 1) .unset
    let dec := cbcDecrypterCryptBlocks some none [] srcLen.toNat dstLen.toNat (overlap == 1) .unset
    return s!"{renderValidation enc}|{renderValidation dec}"
  | iv :: count :: rest =>
    let source ← (rest.take count.toNat).mapM (wordInput 128)
    let table := pairs (rest.drop count.toNat)
    let encrypt := fun block => (table.find? (fun pair => pair.1 == block)).map Prod.snd
    let decrypt := fun block => (table.find? (fun pair => pair.2 == block)).map Prod.fst
    let initial ← wordInput 128 iv
    let encrypted := cryptBlocksEncGeneric encrypt initial source
    if cryptBlocksEnc encrypt initial source != encrypted then
      throw (IO.userError "CBC encryption wrapper differs")
    let bytes := count.toNat * 16
    let (publicResult, indicator) :=
      cbcEncrypterCryptBlocks encrypt (some initial) source bytes (bytes + 1) false .unset
    let publicMatches := match publicResult, encrypted with
      | .ok (actual, some last), some (expected, next) => actual == expected && last == next
      | _, _ => false
    if !publicMatches || !(indicator == .approved) then
      throw (IO.userError "CBC encrypter method differs")
    let encoded := match encrypted with
      | none => "unexpected AES input"
      | some (blocks, nextIV) => render blocks nextIV
    let ciphertext := table.map Prod.snd
    let decoded := renderDecryption (cryptBlocksDecGeneric decrypt initial ciphertext)
    let delegated := renderDecryption (cryptBlocksDec decrypt initial ciphertext)
    if delegated != decoded then
      throw (IO.userError "CBC decryption wrapper differs")
    let (plainResult, plainIndicator) :=
      cbcDecrypterCryptBlocks decrypt (some initial) ciphertext bytes (bytes + 1) false .unset
    let expectedIV := ciphertext.getLast?.getD initial
    let decryptionMatches := match plainResult with
      | .ok (blocks, some finalIV) => blocks == source && finalIV == expectedIV
      | _ => false
    if !decryptionMatches || !(plainIndicator == .approved) then
      throw (IO.userError "CBC decrypter method differs")
    return s!"{encoded}|{decoded}"
  | _ => throw (IO.userError "expected IV and plaintext and AES transcript")
