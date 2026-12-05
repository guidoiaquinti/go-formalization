import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ObjectKind

open GoLean.Go.Types.ObjectKind

def main : IO Unit := runTuple fun row => do
  let value ← match row with
    | [0] => pure Object.unknown
    | [1] => pure .packageName
    | [2] => pure .constant
    | [3, present, alias, parameter] => pure (.typeName (present == 1) (alias == 1) (parameter == 1))
    | [4, present, kind] => pure (.variable (present == 1) kind.toNat)
    | [5, present, receiver] => pure (.function (present == 1) (receiver == 1))
    | [6] => pure .label
    | [7] => pure .builtin
    | [8] => pure .untypedNil
    | _ => throw (IO.userError "incomplete object metadata")
  return match objectKind value with
  | .error () => "panic"
  | .ok name => name
