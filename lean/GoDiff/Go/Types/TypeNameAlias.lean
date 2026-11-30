import GoLean.Go.Types.TypeNameAlias
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.TypeNameAlias

def main : IO Unit := runTuple fun input => do
  let [p, t, same, special] := input | throw (IO.userError "expected TypeName descriptor")
  let pkg := match p with
    | 0 => Package.universe
    | 1 => Package.unsafeSingleton
    | _ => Package.ordinary
  let typ := match t with
    | 0 => Referent.nil
    | 1 => Referent.basic (same != 0) (special != 0)
    | 2 => Referent.nilBasic
    | 3 => Referent.named (same != 0)
    | 4 => Referent.parameter (same != 0)
    | 6 => Referent.nilNamed
    | 7 => Referent.nilParameter
    | 8 => Referent.nilReceiver
    | _ => Referent.other
  return (isAlias pkg typ).map toString |>.getD "panic"
