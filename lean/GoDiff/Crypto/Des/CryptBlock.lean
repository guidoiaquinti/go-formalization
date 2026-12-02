import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.Encrypt
import GoLean.Crypto.Des.InitFeistelBox

def main : IO Unit := do
  let table := ((List.finRange 8).flatMap (fun box =>
    (List.finRange 64).map (GoLean.Crypto.Des.initFeistelBox box))).toArray
  let box := fun s i => table[s * 64 + i]!
  runTuple fun row => do
    match row with
    | [2, src, dst, overlap] =>
      let enc := GoLean.Crypto.Des.desCipherEncrypt box [] 0 src.toNat dst.toNat (overlap == 1)
      let dec := GoLean.Crypto.Des.desCipherDecrypt box [] 0 src.toNat dst.toNat (overlap == 1)
      match enc, dec with
      | .error a, .error b =>
        if a != b then throw (IO.userError "DES validation errors differ")
        return a
      | _, _ => throw (IO.userError "expected validation failure")
    | mode :: word :: keys =>
      let input ← wordInput 64 word
      let subkeys ← keys.mapM (wordInput 64)
      let encryptKeys := if mode == 1 then subkeys.reverse else subkeys
      let decryptKeys := if mode == 1 then subkeys else subkeys.reverse
      let enc := GoLean.Crypto.Des.desCipherEncrypt box encryptKeys input 8 9 false
      let dec := GoLean.Crypto.Des.desCipherDecrypt box decryptKeys input 8 9 false
      match enc, dec with
      | .ok a, .ok b =>
        if a != b then throw (IO.userError "DES block transforms differ")
        return toString a.toNat
      | _, _ => throw (IO.userError "unexpected validation failure")
    | _ => throw (IO.userError "expected direction, block and keys")
