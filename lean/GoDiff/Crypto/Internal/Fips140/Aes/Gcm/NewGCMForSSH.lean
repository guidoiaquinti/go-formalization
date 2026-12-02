import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.NewGCMForSSH

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def render : Except String CounterNonceState → String
  | .error outcome => outcome
  | .ok s =>
    let (block, nonce, tag) := s.core
    s!"{block} {nonce} {tag} {s.prefixReady} {s.noncePrefix} {s.startReady} {s.start} {s.next}"

private def renderXOR : Except String ((Nat × Int × Int) × NonceMaskState) → String
  | .error outcome => outcome
  | .ok ((block, nonce, tag), s) =>
    s!"{block} {nonce} {tag} {s.ready} {s.noncePrefix} {s.mask} {s.next}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [keySize] =>
    let cipher := if keySize = 0 then none else some keySize.toNat
    let ssh := render (newGCMForSSH cipher)
    let tls := render (newGCMForTLS12 cipher)
    let generic := render (newGCMWithCounterNonce cipher)
    let xorCounter := renderXOR (newGCMWithXORCounterNonce cipher)
    let tls13 := renderXOR (newGCMForTLS13 cipher)
    let hpke := renderXOR (newGCMForHPKE cipher)
    return s!"{ssh}|{tls}|{generic}|{xorCounter}|{tls13}|{hpke}"
  | _ => throw (IO.userError "expected one AES key size")
