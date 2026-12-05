import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.InterfaceMethod

open GoLean.Reflect.InterfaceMethod

private def decode : List Int → IO (List Entry)
  | [] => pure []
  | name :: exported :: path :: typ :: rest => do
    return ⟨name.toNat, exported == 1, path.toNat, typ.toNat⟩ :: (← decode rest)
  | _ => throw (IO.userError "incomplete method entry")

def main : IO Unit := runTuple fun row => do
  let index :: owner :: raw := row |
    throw (IO.userError "expected method index and owner")
  let methods ← decode raw
  return match interfaceMethod owner.toNat methods index with
  | none => "zero"
  | some m => s!"{m.name},{m.packagePath},{m.typeIdentity},{m.index}"
