import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.PrinterLifecycle

open GoLean.Fmt

private def fields (state : PrinterLifecycle) : String :=
  String.intercalate "," [toString state.reordered, toString state.goodArgNum,
    toString state.panicking, toString state.erroring, toString state.wrapErrs,
    toString state.formatter.buffer, toString state.formatter.flags,
    toString state.formatter.width, toString state.formatter.precision,
    toString state.bufferLength, toString state.bufferCapacity, toString state.bufferNil,
    toString state.wrappedLength, toString state.wrappedCapacity, toString state.wrappedNil]

def main : IO Unit := runTuple fun row => do
  let [flags, length, capacity, errors, errorCapacity] := row
    | throw (IO.userError "expected fmt printer lifecycle input")
  let bit := flags.toNat.testBit
  let cached : PrinterLifecycle :=
    ⟨bit 0, bit 1, bit 2, bit 3, bit 4, ⟨0, 511, 37, 19, [73]⟩,
      length.toNat, capacity.toNat, bit 5, errors.toNat, errorCapacity.toNat, bit 6⟩
  let initialized := newPrinter cached
  return fields initialized ++ "|" ++ fields (freePrinter initialized)
