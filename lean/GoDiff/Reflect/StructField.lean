import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.StructField

open GoLean.Reflect.TypeField (RawField)
open GoLean.Reflect.StructField

private def fields : List Int → IO (List RawField)
  | [] => pure []
  | name :: typeIdentity :: tag :: offset :: owner :: exported :: anonymous :: rest => do
    let field := ⟨name.toNat, typeIdentity.toNat, tag.toNat, offset.toNat, owner.toNat,
      exported == 1, anonymous == 1⟩
    return field :: (← fields rest)
  | _ => throw (IO.userError "incomplete struct field metadata")

def main : IO Unit := runTuple fun row => do
  let index :: data := row | throw (IO.userError "expected struct field index")
  return match structField (← fields data) index with
  | .error msg => "!" ++ msg
  | .ok f =>
    let path := String.intercalate "." (f.index.map toString)
    s!"{f.name}:{f.typeIdentity}:{f.tag}:{f.offset}:{f.packagePath}:{path}:{f.anonymous}"
