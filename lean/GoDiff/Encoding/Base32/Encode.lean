import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base32.Encode

open GoLean.Encoding.Base32

def main : IO Unit := runTuple fun row => do
  let variant :: initialLength :: bytes := row
    | throw (IO.userError "expected variant, prefix length and bytes")
  let bytes ← bytes.mapM (wordInput 8)
  let standard := "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567".toList.toArray
  let hex := "0123456789ABCDEFGHIJKLMNOPQRSTUV".toList.toArray
  let alphabet : Alphabet := fun i =>
    if variant == 3 then BitVec.ofNat 8 (192+i)
    else BitVec.ofNat 8 (((if variant == 0 then standard else hex)[i]?.getD 'A').toNat)
  let pad := if variant == 1 then none else some (if variant == 3 then 128 else 61)
  let initial := bytes.take initialLength.toNat
  let source := bytes.drop initialLength.toNat
  let render (values : List (BitVec 8)) :=
    String.intercalate " " (toString values.length :: values.map (fun b => toString b.toNat))
  return s!"{render (encode alphabet pad source)} / {render (appendEncode alphabet pad initial source)} / {render (encodeToString alphabet pad source)}"
