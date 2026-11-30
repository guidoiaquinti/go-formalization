import GoLean.Crypto.Internal.ConstantTime
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.ConstantTime
open GoLean.Crypto.Subtle

private def showResult [ToString α] (result : Option α) : String :=
  (result.map toString).getD "panic"

def main : IO Unit := runTuple fun row => do
  let [width, profileBit, flag, byteX, byteY, intX, intY, lessX, lessY, selectedX, selectedY] := row
    | throw (IO.userError "expected typed scalar comparison inputs")
  let profile : Profile := if profileBit == 0 then .intrinsic else .source
  let width := width.toNat
  let a ← wordInput 8 byteX
  let b ← wordInput 8 byteY
  let v := BitVec.ofInt width flag
  let x := BitVec.ofInt width selectedX
  let y := BitVec.ofInt width selectedY
  let result := constantTimeSelect profile v x y
  return String.intercalate " " [
    showResult (boolToUint8 profile (flag == 1)),
    showResult (constantTimeByteEq profile a b),
    showResult (constantTimeEq profile (BitVec.ofInt 32 intX) (BitVec.ofInt 32 intY)),
    showResult (constantTimeLessOrEq profile (BitVec.ofInt width lessX) (BitVec.ofInt width lessY)),
    showResult (result.map BitVec.toInt)
  ]
