import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeField

open GoLean.Reflect.TypeField

private def fields : List Int → IO (List RawField)
  | [] => pure []
  | name :: typeIdentity :: tag :: offset :: owner :: exported :: anonymous :: rest => do
    let field := ⟨name.toNat, typeIdentity.toNat, tag.toNat, offset.toNat, owner.toNat,
      exported == 1, anonymous == 1⟩
    return field :: (← fields rest)
  | _ => throw (IO.userError "incomplete struct field metadata")

def main : IO Unit := runTuple fun row => do
  let result ← match row with
    | 1 :: index :: data => pure (typeField (.struct (← fields data)) index)
    | 0 :: index :: points =>
      pure (typeField (.other (String.ofList (points.map fun point => Char.ofNat point.toNat))) index)
    | _ => throw (IO.userError "expected struct fields or rejected type name")
  return match result with
    | .error msg => "!" ++ msg
    | .ok f =>
      let path := String.intercalate "." (f.index.map toString)
      s!"{f.name}:{f.typeIdentity}:{f.tag}:{f.offset}:{f.packagePath}:{path}:{f.anonymous}"
