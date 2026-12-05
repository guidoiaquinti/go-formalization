import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.GetField

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [index, addressable, n] := row
    | throw (IO.userError "expected fmt struct field input")
  let fields : List (PrintField × Bool) :=
    [(.integer n, true), (.integer n, false), (.interface none, true),
     (.interface (some (.integer n)), true), (.interface (some (.integer n)), false),
     (.interface (some (.pointer none)), true), (.pointer (some n), true),
     (.interface (some (.pointer (some n))), false)]
  let selected := if index < 0 then none else getField fields (addressable != 0) index.toNat
  match selected with
  | none => return "panic"
  | some result =>
    let (kind, nilValue, value) := match result.field with
      | .integer n => ("int", false, n)
      | .pointer n => ("ptr", n.isNone, n.getD 0)
      | .interface _ => ("interface", true, 0)
    return String.intercalate "," [kind, toString nilValue, toString value,
      toString result.addressable, toString result.accessible]
