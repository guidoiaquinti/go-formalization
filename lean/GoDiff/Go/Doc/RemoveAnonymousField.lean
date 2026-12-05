import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.RemoveAnonymousField

open GoLean.Go.Doc

private def field (target : String) (key : Int) : Option RemovableField :=
  if key < 0 then none else
    let shape := key.toNat / 2
    let expr : Option BaseTypeExpr :=
      match shape with
      | 0 => some (.ident target)
      | 1 => some (.ident (target.push (Char.ofNat 255)))
      | 2 => some (.star (.index (.ident target)))
      | 3 => some (.selector (.ident "pkg") target)
      | 4 => some (.selector (.paren (.ident "pkg")) target)
      | 5 => some .other
      | 6 => none
      | _ => some (.paren (.indexList (.ident target)))
    some ⟨key.toNat + 1, key.toNat % 2 == 1, expr⟩

def main : IO Unit := runTuple fun row => do
  let mode :: incomplete :: length :: rest := row | throw (IO.userError "incomplete field fixture")
  let [rawName, cells] := rest.splitOn (-9) | throw (IO.userError "missing field cells")
  let target := String.ofList (rawName.map (Char.ofNat ∘ Int.toNat))
  let methods := if mode == 1 then none else some ⟨
    if mode == 2 then none else some (cells.map (field target)), length.toNat⟩
  let input := if mode == 0 then none else some ⟨methods, incomplete == 1⟩
  let (failed, result) := removeAnonymousField target input
  let status := if failed then "panic" else "ok"
  let rendered := match result with
    | none => "nil"
    | some result =>
      let incomplete := if result.incomplete then "1" else "0"
      match result.methods with
      | none => incomplete ++ ":nil"
      | some list =>
        let backing := list.backing.map fun cells =>
          String.intercalate "," (cells.map fun cell => cell.elim "0" (toString ∘ RemovableField.identity))
        String.intercalate ":" [incomplete, toString list.length, backing.getD "nil"]
  return status ++ ":" ++ rendered
