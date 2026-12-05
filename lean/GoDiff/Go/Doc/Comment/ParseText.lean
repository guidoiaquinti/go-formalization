import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.ParseText

open GoLean.Go.Doc.Comment

private def bytes (s : String) : List (BitVec 8) :=
  s.toUTF8.data.toList.map UInt8.toBitVec

private def wire (data : List (BitVec 8)) : String :=
  String.intercalate "," (data.map (toString ∘ BitVec.toNat))

private def showNode : ParsedText → String
  | .plain body => "p:" ++ wire body
  | .italic body => "i:" ++ wire body
  | .link body url italics => (if italics then "li:" else "lp:") ++ wire body ++ ":" ++ wire url

def main : IO Unit := runTuple fun row => do
  let mode :: prefixKind :: auto :: input := row | throw (IO.userError "missing parseText modes")
  let input ← input.mapM (wordInput 8)
  let words := if mode ≤ 1 then none
    else if mode == 2 then some []
    else some [(bytes "Go", []), (bytes "guide", bytes "https://example.org/guide"),
      (bytes "Éclair", []), (bytes "https://example.org/a(x)", bytes "https://example.net/replacement")]
  let out := if prefixKind == 0 then none
    else if prefixKind == 1 then some []
    else if prefixKind == 2 then some [.plain (bytes "earlier")]
    else some [.italic (bytes "earlier")]
  return match parseText words out input (auto == 1) with
    | .error () => "panic"
    | .ok none => "nil"
    | .ok (some nodes) => "ok" ++ String.join (nodes.map ((";" ++ ·) ∘ showNode))
