import GoLean.Runtime.SpanGeometry
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.SpanGeometry

def main : IO Unit := runTuple fun row => do
  match row with
  | [start, elem, mult, pointer, raw, noScan] =>
    let s : Span := ⟨start.toNat.toUInt64, elem.toNat.toUInt64, mult.toNat.toUInt32⟩
    let p := pointer.toNat.toUInt64
    let b := raw.toNat.toUInt8
    return s!"{base s} {divideByElemSize s p} {objIndex s p} {objBase s p} {makeSpanClass b (noScan != 0)} {sizeclass b} {noscan b}"
  | _ => throw (IO.userError "invalid span geometry fixture")
