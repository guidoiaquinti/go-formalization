import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.InterfaceMethodByName

open GoLean.Reflect.InterfaceMethod
open GoLean.Reflect.InterfaceMethodByName

private def decode : List Int → IO (List Entry)
  | [] => pure []
  | name :: exported :: path :: typ :: rest => do
    return ⟨name.toNat, exported == 1, path.toNat, typ.toNat⟩ :: (← decode rest)
  | _ => throw (IO.userError "incomplete method entry")

def main : IO Unit := runTuple fun row => do
  let present :: query :: owner :: raw := row |
    throw (IO.userError "expected descriptor presence, query and owner")
  let methods ← decode raw
  return match interfaceMethodByName (if present == 0 then none else some (owner.toNat, methods)) query.toNat with
  | (none, false) => "miss"
  | (none, true) => "invalid match"
  | (some _, false) => "invalid miss"
  | (some m, true) => s!"{m.name},{m.packagePath},{m.typeIdentity},{m.index}"
