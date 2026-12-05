import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.ParseLinkedText

open GoLean.Go.Doc.Comment

private def bytes (s : String) : DocNameBytes :=
  s.toUTF8.data.toList.map UInt8.toBitVec

private def wire (data : DocNameBytes) : String :=
  String.intercalate "," (data.map (toString ∘ BitVec.toNat))

private def showText : ParsedText → String
  | .plain body => "p:" ++ wire body
  | .italic body => "i:" ++ wire body
  | .link body url italics => (if italics then "li:" else "lp:") ++ wire body ++ ":" ++ wire url

private def showLabel (label : Option (List ParsedText)) : String :=
  label.map (fun nodes => String.intercalate "|" (nodes.map showText)) |>.getD "nil"

private def showNode : LinkedTextNode → String
  | .text t => showText t
  | .explicitLink url label => "el:" ++ wire url ++ ":" ++ showLabel label
  | .documentationLink target label =>
    "dl:" ++ wire target.importPath ++ ":" ++ wire target.receiver ++ ":" ++
      wire target.name ++ ":" ++ showLabel label

def main : IO Unit := runTuple fun row => do
  let width :: mode :: earlier :: input := row | throw (IO.userError "missing linked text mode")
  let input ← input.mapM (wordInput 8)
  let home : LinkedTextDefinition := ⟨0, bytes "https://example.org/home"⟩
  let nested : LinkedTextDefinition := ⟨1, bytes "https://example.org/nested"⟩
  let sine : LinkedTextDefinition := ⟨2, bytes "https://example.org/sine"⟩
  let pkgs : LookupPkgCallback := fun name =>
    .ok (if name == bytes "guide" then some (bytes "example.org/doc") else none)
  let syms := fun recv name => .ok (recv == [] && name == bytes "Go" ||
      recv == bytes "Type" && name == bytes "Method")
  let parser : Option LinkedTextParser := if mode == 0 then none else
    some ⟨if mode == 1 then none else some [(bytes "Go", [])],
      ⟨if mode == 1 then none else some (some pkgs), some syms⟩,
      if mode == 3 then [] else [(bytes "Go home", some home), (bytes "Alias", some home),
        (bytes "leftRight", some nested), (bytes "math.Sin", some sine), (bytes "Nil", none),
        ([], some home)]⟩
  let result := parseLinkedText width.toNat parser input (if earlier == 1 then [2] else [])
  let content := match result.nodes with
    | .error () => "panic"
    | .ok none => "nil"
    | .ok (some nodes) => "ok" ++ String.join (nodes.map ((";" ++ ·) ∘ showNode))
  let used := ([0, 1, 2] : List Nat).filter (· ∈ result.used)
  return content ++ "@" ++ String.intercalate "," (used.map toString)
