import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterSpec

open GoLean.Go.Doc

private def name (tag : Int) : Option (List Nat) := do
  if tag < 0 then none else
    [[84], [206,169], [104,105,100,100,101,110], [105,110,116], [97,112,112,101,110,100],
      [116,114,117,101], [95], [], [255]][tag.toNat]?

private def expr (id : Nat) (kind : Int) : FilterExprCell :=
  let key := if kind == 1 then some (ExprFilterKey.ident ⟨[65], some true⟩)
    else if kind == 2 then some (.ident ⟨[97], some false⟩)
    else if kind == 3 || kind == 4 then some .invalid else none
  ⟨if kind == 4 then 100 else if kind == 5 then 0 else id, key, none⟩

private def showIdent : Option IdentCell → Nat
  | none => 0
  | some (.source id _) => id
  | some .underscore => 999

private def wire (ids : List Nat) : String := String.intercalate "," (ids.map toString)

def main : IO Unit := runTuple fun row => do
  let mode :: kind :: nameTag :: typ :: elts :: namesLength :: rest := row |
    throw (IO.userError "incomplete filterSpec fixture")
  let [rawRhs, rawNames] := rest.splitOn (-9) | throw (IO.userError "missing value list fixture")
  let typeID := if typ == 0 then none else some typ.toNat
  let names : IdentView := ⟨namesLength.toNat,
    if rawNames.isEmpty then none else some (rawNames.zipIdx.map fun (tag, id) =>
      (name tag).map (.source (id + 1)))⟩
  let input := match kind with
    | 0 => FilterSpecInput.importSpec
    | 2 => .valueSpec (some ⟨if rawRhs.isEmpty then none else
        some (rawRhs.zipIdx.map (fun (t, id) => expr (id+1) t)), elts.toNat, names, typeID⟩)
    | 3 => .valueSpec none
    | 4 => .typeSpec (some ⟨name nameTag, typeID⟩)
    | 5 => .typeSpec none
    | _ => .ignored
  let types : ReaderTypeMap := fun key =>
    if name nameTag != some key then none else
    if mode == 3 then some none else if mode == 4 then some (some 1) else none
  let reader : FilterSpecReader := ⟨if mode == 0 then none else
    some (if mode == 1 then none else some types), 2⟩
  let effect : FilterSpecType (Bool × Option Nat) := fun _ parent typ state =>
    if typ == some 1 then (false, (true, parent))
    else if typ == some 2 then (true, state)
    else (false, state)
  let result := filterSpec reader input (false, none) (fun _ _ _ => (false, [])) effect
  let keep := match result.keep with | none => "panic" | some true => "keep" | some false => "drop"
  let rhs := (result.rhs.map (fun (n, backing) =>
    s!"{n}," ++ (backing.map wire).getD "nil")).getD "-"
  let names := (result.names.map (fun names =>
    s!"{names.length}," ++ ((names.backing.map (wire ∘ List.map showIdent)).getD "nil"))).getD "-"
  return String.intercalate ":" [keep, rhs, names, if result.inserted.isSome then "1" else "0",
    if result.shadowed.isSome then "1" else "0", if result.state.1 then "1" else "0",
    (result.state.2.map toString).getD "-"]
