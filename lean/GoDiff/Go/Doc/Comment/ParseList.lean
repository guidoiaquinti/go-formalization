import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.ParseList

open GoLean.Go.Doc.Comment

private def lines : List Int → IO (List (List (BitVec 8)))
  | [] => pure []
  | len :: rest => do
    if len < 0 || rest.length < len.toNat then throw (IO.userError "invalid line length")
    let bytes ← (rest.take len.toNat).mapM (wordInput 8)
    return bytes :: (← lines (rest.drop len.toNat))
termination_by row => row.length
decreasing_by simp; omega

private def wire (data : List (BitVec 8)) : String :=
  "x" ++ String.join (data.map fun b => "," ++ toString b.toNat)

private def showResult (output : Option ParsedList) : String :=
  match output with
  | none => "panic"
  | some list =>
    "ok:" ++ toString list.forceBlankBefore ++ ":" ++ toString list.forceBlankBetween ++
      String.join (list.items.map fun item =>
        ";" ++ wire item.number ++ String.join (item.paragraphs.map fun body => "/" ++ wire body))

private def showState (state : Option ParagraphState) : String :=
  match state with
  | none => "no-receiver"
  | some state =>
    let defs := state.definitions.map (fun refs =>
      "doc" ++ String.join (refs.map fun ref => ";" ++ wire ref.value.text ++ "/" ++ wire ref.value.url))
    let entries := state.lookup.map (fun table =>
      let cooked := table.map (fun (key, ref) => wire key ++ "=" ++ (ref.map (toString ∘ LinkRef.id)).getD "nil")
      "map" ++ String.join ((cooked.mergeSort (· ≤ ·)).map fun line => ";" ++ line))
    defs.getD "no-doc" ++ " " ++ entries.getD "no-map"

def main : IO Unit := runTuple fun row => do
  let mode :: before :: row := row | throw (IO.userError "missing parser mode")
  let input ← lines row
  let initial : Option ParagraphState :=
    if mode == 0 then none
    else some ⟨if mode == 2 then none else some [], if mode == 3 then none else some [], 0⟩
  let (result, state) := parseList initial input (before != 0)
  return showResult result ++ " " ++ showState state
