import GoLean.Go.Types.InterfaceMethods
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.InterfaceMethods

private def ms : List GoLean.Go.Types.TypeSetMethods.Method :=
  [⟨1,⟨none,[65]⟩⟩,⟨2,⟨none,[77]⟩⟩,⟨3,⟨none,[90]⟩⟩]

private def sets : List Set :=
  [⟨1, [], none, false⟩, ⟨2, ms, none, false⟩, ⟨3, [], none, true⟩,
   ⟨4, [], some [true], false⟩, ⟨5, [], some [false], false⟩,
   ⟨6, [], some [], false⟩, ⟨7, ms, some [true], false⟩]

def main : IO Unit := runTuple fun row => do
  let [op, kind, full, cached, checker, index, stop] := row | throw (IO.userError "invalid interface method fixture")
  let some t := sets[kind.toNat]? | throw (IO.userError "unknown interface fixture")
  let s : State := ⟨full != 0, if cached == 0 then none else some t, t, checker != 0, checker != 0⟩
  let (receipt, result) :=
    match op with
    | 0 => let (set, next) := typeSet s; (toString set.identity, next)
    | 1 => ("self", complete s)
    | 2 => ("ok", cleanup s)
    | 3 => let (v, next) := numMethods s; (toString v, next)
    | 4 => let (v, next) := method s index; ((v.map (toString ∘ GoLean.Go.Types.TypeSetMethods.Method.identity)).getD "panic", next)
    | 5 =>
      let (v, next) := methods s stop.toNat
      (String.intercalate "," (v.map (toString ∘ GoLean.Go.Types.TypeSetMethods.Method.identity)), next)
    | 6 => let (v, next) := empty s; (toString v, next)
    | 7 => let (v, next) := isMethodSet s; (toString v, next)
    | _ => let (v, next) := isComparable s; (toString v, next)
  return s!"{receipt}|{result.complete}|{(result.cached.map Set.identity).getD 0}|{result.hasChecker}|{result.hasPositions}"
