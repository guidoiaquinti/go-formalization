import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.CheckNextValue

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [offset, peek, value, suffix, last] := row | throw (IO.userError "expected five fields")
  let option := fun n : Int => if n == 0 then none else some n.toNat
  let result := checkNextValue offset.toNat (option peek) (option value) (option suffix) (last != 0)
  let error := match result.error with
    | none => "ok"
    | some (.peek code) => s!"peek {code}"
    | some (.value code) => s!"value {code}"
    | some (.suffix code) => s!"suffix {code}"
  return s!"{result.peekPos} {result.peekError.getD 0} {result.readOffset} {error}"
