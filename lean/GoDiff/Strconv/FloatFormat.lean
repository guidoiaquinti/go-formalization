import GoLean.Strconv.FloatFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv.FloatFormat
open GoLean.Strconv.FloatText (Bytes)

private def wire (output : Bytes) : String := String.intercalate "," (output.map toString)
private def render : Except String Bytes → String
  | .ok output => wire output
  | .error issue => "panic:" ++ issue

private def decimalWire (word : Nat) (power : Int) : String :=
  if word == 0 then "0,0" else
    let (d,p) := (List.range 20).foldl (fun (d,p) _ =>
      if d % 10 == 0 then (d / 10, p + 1) else (d,p)) (word,power)
    s!"{d},{p}"

def main : IO Unit := runTuple fun row => do
  let raw :: raw32 :: ima :: format :: prec :: width :: complexWidth :: m :: exp :: n :: p ::
      fixedType :: shM :: shE :: narrow :: data := row
    | throw (IO.userError "expected float format fixture")
  let raw ← wordInput 64 raw
  let raw32 ← wordInput 32 raw32
  let ima ← wordInput 64 ima
  let m ← wordInput 64 m
  let shM ← wordInput 64 shM
  let dst := data.map Int.toNat
  let f := format.toNat
  let fixed := fixedWidthFloat m exp n.toNat p fixedType.toNat
  let short := shortFloat shM shE (narrow != 0)
  return String.intercalate "|" [
    decimalWire fixed.1.toNat fixed.2, decimalWire short.1.toNat short.2,
    wire (ftoa32 dst raw32 f prec), wire (ftoa64 dst raw f prec),
    render (appendFloat dst raw f prec width), render (formatFloat raw f prec width),
    render (publicAppendFloat dst raw f prec width), render (publicFormatFloat raw f prec width),
    render (appendComplex dst raw ima f prec complexWidth), render (formatComplex raw ima f prec complexWidth),
    render (publicFormatComplex raw ima f prec complexWidth)]
