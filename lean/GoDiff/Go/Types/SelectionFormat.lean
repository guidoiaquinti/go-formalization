import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.SelectionFormat

open GoLean.Go.Types.SelectionFormat

private def chars (values : List Int) : String :=
  String.ofList (values.map fun v => Char.ofNat v.toNat)

private def qualify (mode : Nat) (text : String) : String :=
  let localPrefix := match mode with
    | 1 => "host." | 2 | 4 => "" | 3 => "H." | _ => "probe/host."
  let external := match mode with
    | 1 => "dep." | 2 => "" | 3 => "D." | _ => "probe/dep."
  String.join (text.toList.map fun c =>
    if c == '@' then localPrefix else if c == '%' then external else String.singleton c)

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: unsafePkg :: raw =>
    let pkg := if unsafePkg == 1 then some ⟨"unsafe","unsafe",[]⟩ else none
    return builtinString (chars raw) pkg
  | 1 :: k :: mode :: nr :: nn :: raw =>
    let kind := if k == 0 then SelectionKind.field
      else if k == 1 then .method else .expression
    let recv := chars (raw.take nr.toNat)
    let rest := raw.drop nr.toNat
    let name := chars (rest.take nn.toNat)
    let typeText := chars (rest.drop nn.toNat)
    let qualified := selectionString kind (qualify mode.toNat recv) name (qualify mode.toNat typeText)
    let defaultText := selectionMethodString kind (qualify 0 recv) name (qualify 0 typeText)
    return qualified ++ "|" ++ defaultText
  | _ => throw (IO.userError "incomplete selection format profile")
