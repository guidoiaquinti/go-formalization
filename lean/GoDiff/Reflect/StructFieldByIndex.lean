import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.StructFieldByIndex

open GoLean.Reflect.TypeFieldByIndex
open GoLean.Reflect.StructFieldByIndex
open GoLean.Reflect.TypeField (RawField)

private def fields : List Int → IO (List RawField)
  | [] => pure []
  | n :: t :: tag :: off :: pkg :: exp :: anon :: tail => do
    let rest ← fields tail
    return ⟨n.toNat, t.toNat, tag.toNat, off.toNat, pkg.toNat, exp == 1, anon == 1⟩ :: rest
  | _ => throw (IO.userError "incomplete field")

private def decode : Nat → List Int → IO (List Descriptor)
  | 0, [] => pure []
  | count + 1, kind :: size :: rest => do
    let payload := rest.take size.toNat
    let remaining := rest.drop size.toNat
    let descriptor ← if kind == 1 then
      pure (.struct (← fields payload))
    else
      match payload with
      | element :: codepoints =>
        let name := String.ofList (codepoints.map fun c => Char.ofNat c.toNat)
        pure (.other name (if element < 0 then none else some element.toNat))
      | _ => throw (IO.userError "missing element")
    return descriptor :: (← decode count remaining)
  | _, _ => throw (IO.userError "invalid descriptors")

def main : IO Unit := runTuple fun row => do
  let root :: length :: rest := row | throw (IO.userError "missing path")
  let count :: data := rest.drop length.toNat | throw (IO.userError "missing descriptor count")
  let descs ← decode count.toNat data
  let types : Types := fun id => descs[id]?.getD (.other "<unknown>")
  return match structFieldByIndex types root.toNat (rest.take length.toNat) with
  | .error msg => "!" ++ msg
  | .ok f =>
    let path := String.intercalate "." (f.index.map toString)
    s!"{f.name}:{f.typeIdentity}:{f.tag}:{f.offset}:{f.packagePath}:{path}:{f.anonymous}"
