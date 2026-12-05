import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.LookupType

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let kind :: entry :: raw := row | throw (IO.userError "missing reader project flags")
  let name ← raw.mapM (wordInput 8)
  let name := name.map BitVec.toNat
  let types : ReaderTypeMap := fun key =>
    if key == name then
      if entry == 0 then none else if entry == 1 then some none else some (some 1)
    else none
  let reader := if kind == 0 then none else if kind == 1 then some none else some (some types)
  match lookupType name reader with
  | .error () => return "panic"
  | .ok .nil => return "nil"
  | .ok (.existing id) => return s!"existing:{id}"
  | .ok (.inserted new) =>
    let nameWire := String.intercalate "," (new.name.map toString)
    let docWire := String.intercalate "," (new.doc.map toString)
    return s!"insert:{nameWire}:{docWire}:{new.hasDecl}:{new.isEmbedded}:{new.isStruct}:{new.embedded.isSome}:{new.values.isSome}:{new.funcs.isSome}:{new.methods.isSome}"
