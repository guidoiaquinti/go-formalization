import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.DeriveKey

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def unpack (length : Nat) (n : Int) : CMACBytes :=
  (List.range length).map (fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - 1 - i))))

def main : IO Unit := runTuple fun row => do
  match row with
  | [label, rawContext, k1, firstInput, firstTag, secondInput, secondTag] =>
    let bytes := unpack 12 rawContext
    if fits : bytes.toArray.size = 12 then
      let context : Vector (BitVec 8) 12 := ⟨bytes.toArray, fits⟩
      let a := unpack 16 firstInput
      let b := unpack 16 secondInput
      let encrypt := fun input =>
        if input == a then some (unpack 16 firstTag)
        else if input == b then some (unpack 16 secondTag)
        else none
      let mac := cmacMAC encrypt (unpack 16 k1) []
      return match deriveKey mac (← wordInput 8 label) context with
      | none => "unexpected encryption input"
      | some key => toString (key.foldl (fun value byte => 256 * value + byte.toNat) 0)
    else throw (IO.userError "expected twelve context bytes")
  | _ => throw (IO.userError "expected label, context, subkey and two encryption pairs")
