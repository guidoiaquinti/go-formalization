import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.MethodSetAdd

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let storage :: entry :: argument :: level :: oldLevel :: raw := row
    | throw (IO.userError "incomplete methodSet.add profile")
  let name ← raw.mapM (wordInput 8)
  let name := name.map BitVec.toNat
  let incoming : AddMethod := ⟨1, ⟨[105], name, 1, [114], [111], level⟩, some 1⟩
  let old : AddMethod := if entry == 4 then incoming else
    ⟨2, ⟨[111], [120], if entry == 3 then 0 else 2, [114], [111], oldLevel⟩, some 2⟩
  let methods : AddMethods := fun key =>
    if key != name || entry == 0 then none else if entry == 1 then some none else some (some old)
  match methodSetAdd (if storage == 0 then none else some methods)
      (if argument == 0 then none else some incoming) 3 with
  | .error () => return "panic"
  | .ok none => return "retained"
  | .ok (some (key, final)) =>
    let nameWire := String.intercalate "," (key.map toString)
    return s!"{final.identity}:{nameWire}:{final.method.level}:{final.method.decl}:{final.method.doc.isEmpty}:{final.method.recv.isEmpty}:{final.method.orig.isEmpty}:{final.examples.isSome}"
