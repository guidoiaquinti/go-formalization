import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeCapabilities

open GoLean.Reflect

private def identity : TypeIdentity → String
  | .atom n => toString n
  | .array n elem => s!"a{n}.{identity elem}"
  | .slice elem => s!"s.{identity elem}"

private def optionalId : Option TypeIdentity → String
  | none => "-"
  | some t => identity t

def main : IO Unit := runTuple fun row => do
  let [typeId, kind, shape, boxed, route, field] := row
    | throw (IO.userError "expected reflection type and value profile")
  let atom := TypeIdentity.atom typeId.toNat
  let element := if shape == 0 then some atom else if shape == 1 then
    some (.array (typeId.toNat + 37) atom) else none
  let dynamic := if boxed == 2 && typeId == 20 then some (.atom 27)
    else if boxed == 1 && kind != 20 then some atom else none
  let valueKind := if route == 0 then 0 else kind.toNat
  let addressable := [2,3,5,7,8].contains route
  let pkgPath := if [0,2,4].contains field then "" else "fixture"
  return s!"{optionalId (sliceOf element)}|{optionalId (typeOf dynamic)}|{identity (typeFor atom)}|{structFieldIsExported pkgPath}|{valueCanAddr addressable}|{valueCanComplex valueKind}|{valueCanFloat valueKind}"
