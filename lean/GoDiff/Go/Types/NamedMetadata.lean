import GoLean.Go.Types.NamedMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.NamedMetadata

private def listWire (values : List Nat) : String :=
  String.intercalate "," (values.map toString)

private def wire (t : NamedView) : String :=
  let list (values : Option (List Nat)) := values.map listWire |>.getD "-"
  s!"{namedObj t}:{namedOrigin t}:{(namedRhs t).getD 0}:{(namedUnderlying t).getD 0}:{list (namedTypeParams t)}:{list (namedTypeArgs t)}:{namedNumMethods t}"

def main : IO Unit := runTuple fun row => do
  let object :: kind :: methodCount :: selected :: args := row
    | throw (IO.userError "expected named type fixture")
  let id := object.toNat
  let methods := methodCount.toNat
  let bare : NamedView := ⟨id,id,none,none,none,none,methods⟩
  let (bound, indices) := namedSetTypeParams bare ((List.range args.length).map (· + 1))
  let origin := namedSetUnderlying bound kind.toNat
  let instantiated := if args.isEmpty then "-" else
    let info : InstanceView := ⟨id,id,args.map Int.toNat,methods⟩
    let concrete : NamedView := ⟨id+100,id+200,some info,origin.params,some 5,some 5,0⟩
    wire concrete ++ ":" ++ toString ((args[selected.toNat]!).toNat)
  return s!"{(namedUnderlying bare).getD 0}|{wire origin}|{listWire (indices.map Prod.snd)}|{instantiated}"
