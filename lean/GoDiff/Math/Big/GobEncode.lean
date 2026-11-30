import GoLean.Math.Big.GobEncode
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.GobEncode

private def wire (b : Bytes) (nilValue : Bool) : String :=
  if nilValue then "nil" else
    let hex := "0123456789abcdef".toList.toArray
    String.ofList (b.flatMap fun v => [hex[v.toNat / 16]!, hex[v.toNat % 16]!])

def main : IO Unit := runTuple fun row => do
  let [width, flags, n, rNum, rDen, form, negative, mode, accuracy, p, e, sig] := row |
    throw (IO.userError "expected native width and three gob fixtures")
  let flag := flags.toNat.testBit
  let intValue := if flag 0 then none else some n
  let gcd := rNum.natAbs.gcd rDen.toNat
  let ratio := ⟨rNum / Int.ofNat gcd, if flag 3 then 0 else rDen.toNat / gcd⟩
  let ratValue := if flag 1 then none else some ratio
  let wordBits := width.toNat*8
  let nBits := sig.toNat.log2+1
  let nWords := (nBits+wordBits-1)/wordBits
  let mantissa := sig.toNat * 2^(nWords*wordBits-nBits)
  let floatValue := if flag 2 then none else
    some ⟨form.toNat, negative != 0, mode.toNat, accuracy, p.toNat, e, mantissa, nWords⟩
  return String.intercalate "|" [
    wire (intGobEncode intValue) (flag 0),
    wire (ratGobEncode ratValue) (flag 1),
    wire (floatGobEncode width.toNat floatValue) (flag 2)]
