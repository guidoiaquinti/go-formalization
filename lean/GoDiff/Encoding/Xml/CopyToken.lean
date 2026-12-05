import GoLean.Encoding.Xml.CopyToken

open GoLean.Encoding.Xml

private def parseNat (s : String) : IO Nat :=
  match s.toNat? with
  | some n => pure n
  | none => throw (IO.userError s!"invalid number: {s}")

private def encodeData (data : Data) : String :=
  match data with
  | none => "nil"
  | some bytes => "some" ++ String.join (bytes.map (fun b => "," ++ toString b))

private def nameText (name : Name) : String := name.space ++ ":" ++ name.localPart

private def encodeAttrs (attrs : Option (List Attr)) : String :=
  match attrs with
  | none => "nil"
  | some items =>
    "some" ++ String.join (items.map (fun a => "," ++ nameText a.name ++ ":" ++ a.value))

private def encodeToken (token : Token String) : String :=
  match token with
  | .charData data => "char:" ++ encodeData data
  | .comment data => "comment:" ++ encodeData data
  | .directive data => "directive:" ++ encodeData data
  | .procInst p => "proc:" ++ p.target ++ ":" ++ encodeData p.inst
  | .startElement e => "start:" ++ nameText e.name ++ ":" ++ encodeAttrs e.attrs
  | .other value => "other:" ++ value

private def observeBytes (token : Token String) (index value : Nat) : List String :=
  let views := byteTokenViews token
  [encodeToken (copyToken token), encodeData (writeOriginal views index value).copied,
    encodeData (writeCopy views index value).original]

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let index :: value :: data :: name1 :: name2 :: target :: attrKind :: attrIndex :: other :: attrs :=
        row.trimAscii.toString.splitOn " "
      | throw (IO.userError "invalid CopyToken row")
    let i ← parseNat index
    let v ← parseNat value
    let a ← parseNat attrIndex
    let bs ← if data == "nil" then pure none else some <$> (data.splitOn ",").tail.mapM parseNat
    let attributes : List Attr := attrs.map (fun s => ⟨⟨name2, s⟩, target⟩)
    let e : StartElement := ⟨⟨name1, name2⟩, if attrKind == "nil" then none else some attributes⟩
    let replacement : Attr := ⟨⟨name1, target⟩, name2⟩
    let eToken : Token String := .startElement e
    let result := copyToken eToken
    let .startElement copied := result | throw (IO.userError "copy changed the dynamic type")
    let fields := observeBytes (.charData bs) i v ++ observeBytes (.comment bs) i v ++
      observeBytes (.directive bs) i v ++ observeBytes (.procInst ⟨target, bs⟩) i v ++
      [encodeToken result, encodeAttrs (attrViews e copied a replacement false).2.attrs,
        encodeAttrs (attrViews e copied a replacement true).1.attrs,
        encodeToken (copyToken (.other other))]
    stdout.putStrLn (String.intercalate " " fields)
