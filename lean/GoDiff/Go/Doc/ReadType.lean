import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ReadType

open GoLean.Go.Doc

private def field (code : Int) : ReadTypeField :=
  match code with
  | -1 => .invalid
  | 0 => .named
  | 1 => .anonymous (.ident "T") 2
  | 2 => .anonymous (.star (.ident "T")) 2
  | 3 => .anonymous (.selector (.ident "pkg") "U") 3
  | 4 => .anonymous (.paren (.star (.ident "U"))) 3
  | 5 => .anonymous (.ident "Parent") 1
  | 7 => .anonymous (.ident "U") 3
  | _ => .anonymous .other 4

private def nameOf (code : Int) : Option (List Nat) :=
  match code with
  | 0 => some [80, 97, 114, 101, 110, 116]
  | 1 => some [95]
  | 2 => some []
  | _ => none

def main : IO Unit := runTuple fun row => do
  let storage :: entry :: edgeMap :: nameTag :: preserve :: declTag :: specTag :: kind :: childTag :: codes := row
    | throw (IO.userError "incomplete reader profile")
  let name := nameOf nameTag
  let types : ReaderTypeMap := fun key =>
    if name == some key && entry != 0 then
      if entry == 1 then some none else some (some 1)
    else if key == [84] then
      if childTag == 1 then some none else if childTag == 2 then some (some 2) else none
    else none
  let reader := if storage == 0 then none else if storage == 1 then some none else some (some types)
  let live := storage == 2 && entry == 2 && name.isSome
  let state : ReadTypeState := ⟨reader, edgeMap == 1, if live then [111, 108, 100] else [], live⟩
  let specDoc := match specTag with
    | 1 => some (.ok [83, 10])
    | 2 => some (.error ())
    | 3 => some (.ok [])
    | _ => none
  let decl := match declTag with
    | 1 => some none
    | 2 => some (some (.ok [68, 10]))
    | 3 => some (some (.error ()))
    | _ => none
  let shape := match kind with
    | 1 => ReadTypeShape.struct (codes.map field)
    | 2 => .interface (codes.map field)
    | 3 | 4 => .invalid
    | _ => .other
  let spec := if nameTag == -2 then none else some (ReadTypeSpec.mk name specDoc shape)
  let result := readType state spec decl (preserve == 1) 1
  let doc := String.intercalate "," (result.doc.map toString)
  let associated := result.associated.map toString |>.getD "old"
  let inserted := [1, 2, 3].map fun id => toString (result.inserted.contains id)
  let marked := [1, 2, 3].map fun id => toString (result.marked.contains id)
  let edges := [1, 2, 3].map fun id =>
    ((result.edges.find? (fun edge => edge.1 == id)).map (fun edge => toString edge.2)).getD "-"
  return s!"{result.panicked}:{result.insertedParent}:{associated}:{result.clearedSpec && specTag != 0}:{result.clearedDecl && declTag > 1}:{doc}:{result.isStruct}@{String.intercalate "," inserted}@{String.intercalate "," marked}@{String.intercalate "," edges}"
