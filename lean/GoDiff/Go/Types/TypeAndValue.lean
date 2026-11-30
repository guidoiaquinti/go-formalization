import GoLean.Go.Types.TypeAndValue
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.TypeAndValue

def main : IO Unit := runTuple fun row => do
  let [mode, nilType] := row | throw (IO.userError "expected operand mode and canonical-nil flag")
  let v : Metadata := ⟨UInt8.ofNat mode.toNat, nilType != 0⟩
  let flags := [isVoid v, isType v, isBuiltin v, isValue v, isNil v, addressable v, assignable v, hasOk v]
  return toString (flags.zipIdx.foldl (fun mask (flag,i) => if flag then mask + 2^i else mask) (0 : Nat))
