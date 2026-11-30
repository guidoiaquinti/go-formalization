import GoLean.Go.Types.AliasMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.AliasMetadata

private def listWire (values : List Nat) : String :=
  String.intercalate "," (values.map toString)

private def wire (a : AliasView) : String :=
  let list (values : Option (List Nat)) := values.map listWire |>.getD "-"
  s!"{aliasObj a}:{aliasOrigin a}:{aliasRhs a}:{aliasUnderlying a}:{list (aliasTypeParams a)}:{list (aliasTypeArgs a)}"

def main : IO Unit := runTuple fun row => do
  let object :: kind :: selected :: args := row | throw (IO.userError "expected alias fixture")
  let generic := !args.isEmpty
  let rhs : TypeLink :=
    if generic then .plain 4
    else match kind with
      | 1 => .plain 1
      | 2 => .named 2 1
      | _ => .alias 3 (.alias 6 (.named 2 1))
  let origin : AliasView := ⟨object.toNat,object.toNat,object.toNat,object.toNat,rhs,none,none⟩
  let (bound, indices) := aliasSetTypeParams origin ((List.range args.length).map (· + 1))
  let instantiated := if generic then
      wire {bound with identity := object.toNat + 100, object := object.toNat + 200, rhs := .plain 5, args := some (args.map Int.toNat)}
        ++ ":" ++ toString ((args[selected.toNat]!).toNat)
    else "-"
  return s!"{wire bound}|{listWire (indices.map Prod.snd)}|{instantiated}"
