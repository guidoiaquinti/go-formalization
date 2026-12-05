import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NewBuiltin

open GoLean.Go.Types.NewBuiltin

def main : IO Unit := runTuple fun row => do
  let [id] := row | throw (IO.userError "missing builtin ID")
  return match newBuiltin 0 id with
  | .error () => "panic"
  | .ok (first, state) =>
    match newBuiltin state id with
    | .error () => "second allocation failed"
    | .ok (second, _) =>
      s!"{first.builtinId}:{first.name}:{first.typeIsInvalid}:{first.parent.isNone}:{first.pos}:{first.packageIdentity.isNone}:{first.order}:{first.scopePos}:{first.identity != second.identity}"
