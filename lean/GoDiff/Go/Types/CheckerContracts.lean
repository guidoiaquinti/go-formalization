import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerContracts

open GoLean.Go.Types.CheckerContracts

private def syntaxCatalogue : Array (BoundSyntax × Bool × String) :=
  #[(.other,false,"int"),(.other,false,"[]int"),(.other,false,"Local"),
    (.other,true,"any"),(.other,true,"comparable"),(.tilde,false,"~int"),
    (.tilde,false,"~[]byte"),(.union,false,"~int | string"),
    (.other,true,"interface{~int | string}"),(.other,true,"Constraint")]

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, version, required] => return toString (checkerAllowVersion version required)
  | [1, lhs, own, initCount, typePresent] =>
    let init := if initCount < 0 then none else some initCount.toNat
    return match checkerArityMatch lhs.toNat own.toNat init (typePresent == 1) with
      | .none => "ok"
      | .missingType => "missing-type:10"
      | .excessOwn index => s!"excess-own:{100+index}"
      | .excessInherited => "excess-inherited:10"
      | .missingInitializer index => s!"missing-init:{10+index}"
  | [2, form] =>
    let (syn, iface, rendered) := syntaxCatalogue[form.toNat]?.getD (.other,false,"")
    return checkerBound syn iface ++ ":" ++ rendered
  | _ => throw (IO.userError "incomplete checker rule profile")
