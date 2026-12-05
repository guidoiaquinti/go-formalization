import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ComputeMethodSets

open GoLean.Go.Doc

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat
private def asString (s : List Nat) : String := String.ofList (s.map Char.ofNat)
private def typeName (id : Nat) : String := ["A", "B", "C"][id]?.getD "?"
private def bit (mask index : Nat) : Bool := mask / 2^index % 2 == 1

private def method (id : Nat) (pointer : Bool) : EmbeddedMethod :=
  let owner := typeName id
  let recv := bytes (if pointer then "*" ++ owner else owner)
  ⟨⟨id + 1, ⟨bytes owner, [88], id + 1, recv, recv, 0⟩, none⟩, .rewrite pointer⟩

private def fields (initial : Bool) (cells : List Int) : RemoveInterface :=
  let entries := cells.zipIdx.map fun (cell, idx) =>
    let name := if cell.toNat % 3 == 0 then "int" else if cell.toNat % 3 == 1 then "error" else "keep"
    some (⟨idx + 1, cell ≥ 3, some (.ident name)⟩ : RemovableField)
  ⟨some ⟨some entries, entries.length⟩, initial⟩

def main : IO Unit := runTuple fun row => do
  let structMask :: firstEdge :: secondEdge :: declarations :: pointerMask :: shadows ::
      initiallyIncomplete :: cells := row | throw (IO.userError "incomplete method-set fixture")
  let nodes := (List.range 3).map fun id =>
    let edge := if id == 0 then firstEdge.toNat else if id == 1 then secondEdge.toNat else 0
    let edges := if edge == 0 then [] else [(id + 1, edge == 2)]
    let methods := if bit declarations.toNat id then [some (method id (bit pointerMask.toNat id))] else []
    (⟨methods, edges⟩ : EmbeddedNode)
  let types := (List.range 3).map fun id =>
    (⟨id, bytes (typeName id), bit structMask.toNat id⟩ : MethodSetType)
  let edits := (["int", "error"].zipIdx).filterMap fun (name, i) =>
    if bit shadows.toNat i then
      some (name, if i == 0 && initiallyIncomplete == 2 then [0, 1, 0] else [0, 0])
    else none
  let result := computeMethodSets nodes.toArray types edits
    ⟨fun id => some (fun key =>
        if key == [88] && bit declarations.toNat id then
          some (some (method id (bit pointerMask.toNat id)).doc)
        else none),
      fun id => if id == 0 then some (fields (initiallyIncomplete == 1) cells) else none,
      100⟩
  let methods := (List.range 3).map fun id =>
    match ((result.state.methods id).bind (· [88])).join with
    | none => "-"
    | some entry =>
      let m := entry.method
      String.intercalate "," [asString m.doc, asString m.recv, asString m.orig, toString m.level]
  let interface := (result.state.interfaces 0).getD ⟨none, false⟩
  let visible := (interface.methods.map fun a => (a.backing.getD []).take a.length).getD []
  let visible := String.intercalate "," (visible.map fun f => toString ((f.map RemovableField.identity).getD 0))
  return s!"{if result.panicked then "panic" else "ok"}:{String.intercalate "|" methods}:{if interface.incomplete then 1 else 0}:{visible}"
