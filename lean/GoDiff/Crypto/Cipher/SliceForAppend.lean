import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.SliceForAppend
import GoLean.Crypto.Internal.Fips140.Mldsa.SliceForAppend
import GoLean.Crypto.Internal.Fips140.Mlkem.SliceForAppend
import GoLean.Crypto.Tls.SliceForAppend

open GoLean.Crypto.Cipher

private def formatSlices (result : Option AppendSlices) : String :=
  match result with
  | none => "panic"
  | some slices =>
    let render (values : List (BitVec 8)) :=
      String.intercalate "," (values.map (fun b => toString b.toNat))
    s!"{slices.reused}|{render slices.head}|{render slices.tail}"

def main : IO Unit := runTuple fun row => do
  let [capacity, length, extra] := row | throw (IO.userError "expected slice profile")
  let backing := (List.range capacity.toNat).map (fun i => BitVec.ofNat 8 (i + 1))
  let cipherResult := sliceForAppend backing length.toNat extra
  let internal := GoLean.Crypto.Internal.Fips140.Aes.Gcm.sliceForAppend backing length.toNat extra
  let mlkem := GoLean.Crypto.Internal.Fips140.Mlkem.sliceForAppend backing length.toNat extra
  let mldsa := GoLean.Crypto.Internal.Fips140.Mldsa.sliceForAppend backing length.toNat extra
  let tls := GoLean.Crypto.Tls.sliceForAppend backing length.toNat extra
  return String.intercalate ";" ([cipherResult, internal, mlkem, mldsa, tls].map formatSlices)
