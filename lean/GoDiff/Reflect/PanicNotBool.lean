import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.PanicNotBool

open GoLean.Reflect.PanicNotBool

def main : IO Unit := runTuple fun row => do
  let [kind, route] := row | throw (IO.userError "expected kind and caller route")
  let caller ← match route with
    | 0 => pure none
    | 1 => pure (some "reflect.Value.GoLeanPanicNotBoolProbe")
    | 2 => pure (some "reflect.Value.Bool")
    | _ => throw (IO.userError "unknown panicNotBool caller")
  return match panicNotBool kind.toNat caller with
    | .ok () => "ok"
    | .error failure => s!"!{failure.method}:{failure.kind}"
