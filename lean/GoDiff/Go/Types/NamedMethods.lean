import GoLean.Go.Types.NamedMethods
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ObjectID GoLean.Go.Types.NamedMethods

private def bytes (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat
private def names := ["M","m","K","k","_","other"].map bytes
private def packages : List PackagePath := [none,some (bytes "alpha"),some (bytes "alpha"),some (bytes "beta"),some []]
private def receipt (ms : List Method) := String.intercalate "," (ms.map fun m => toString m.identity)

private def ordinary (row : List Int) : IO String := do
  let [mask, query, fold, owner, modifier, name, inst, stop] := row |
    throw (IO.userError "invalid named methods fixture")
  let pkg := packages[owner.toNat]!
  let ms := (List.range 5 |>.filter fun i => mask.toNat.testBit i).map
    (fun i => Method.mk (i+1) ⟨pkg,names[i]!⟩)
  let incoming : Method := ⟨6,⟨packages[modifier.toNat]!,names[name.toNat]!⟩⟩
  let sampled := methodIndex ms names[query.toNat]! (fold != 0)
  let outcome := addMethod pkg (inst != 0) ms incoming
  let state := outcome.getD ms
  let .ordinary seen := iterateMethods (.ordinary state) stop.toNat | throw (IO.userError "wrong iteration domain")
  return s!"{(sampled.map toString).getD "-1"}|{outcome.isNone}|{receipt state}|{receipt seen}"

private def fixtureOrigins : Array OriginMethod :=
  #[⟨.scalar, false⟩, ⟨.slice, true⟩, ⟨.fixedBool,false⟩]

private def instanceTrace (arg : Nat) (ops : List Int) : IO String := do
  let mut state : InstanceState := {}
  let mut observations := []
  for op in ops do
    let (seen, next) ←
      if op < 0 then do
        let .instantiated seen next := iterateMethods (.instantiated fixtureOrigins arg state) ((-op-1).toNat) |
          throw (IO.userError "wrong iteration domain")
        pure (seen, next)
      else do
        let some (item, next) := instanceMethod fixtureOrigins arg op.toNat state |
          throw (IO.userError "invalid method index")
        pure ([item], next)
    state := next
    let methods := String.intercalate "," (seen.map fun m =>
      s!"{m.identity}:{m.parameterType}:{m.pointerReceiver}")
    observations := observations ++ [s!"{methods}/{state.expanded}/{state.hasContext}/{state.complete}"]
  return String.intercalate "|" observations

def main : IO Unit := runTuple fun row =>
  match row with
  | -1 :: arg :: ops => instanceTrace arg.toNat ops
  | _ => ordinary row
