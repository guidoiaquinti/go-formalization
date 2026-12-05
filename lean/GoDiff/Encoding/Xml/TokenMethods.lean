import GoLean.Encoding.Xml.TokenMethods

open GoLean.Encoding.Xml

def parseNat (s : String) : IO Nat :=
  match s.toNat? with
  | some n => pure n
  | none => throw (IO.userError s!"invalid number: {s}")

def readData (s : String) : IO Data :=
  if s == "nil" then pure none else
    some <$> (s.splitOn ",").tail.mapM parseNat

def showData (data : Data) : String :=
  match data with
  | none => "nil"
  | some bytes => "some" ++ String.join (bytes.map (fun b => "," ++ toString b))

def readAttr (s : String) : IO Attr :=
  match s.splitOn ":" with
  | [space, localPart, value] => pure ⟨⟨space, localPart⟩, value⟩
  | _ => throw (IO.userError s!"invalid attribute: {s}")

def showName (n : Name) : String := n.space ++ ":" ++ n.localPart

def showAttrs (attrs : Option (List Attr)) : String :=
  match attrs with
  | none => "nil"
  | some items =>
    "some" ++ String.join (items.map (fun a => "," ++ showName a.name ++ ":" ++ a.value))

def byteViews (state : CopyState) (i x : Nat) : List String :=
  [state.copied, (writeOriginal state i x).original, (writeOriginal state i x).copied,
   (writeCopy state i x).original, (writeCopy state i x).copied].map showData

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let [index, value, data, target, space, localPart, attrIndex, replacement, attrs] :=
      row.trimAscii.toString.splitOn " "
      | throw (IO.userError "invalid XML token row")
    let i ← parseNat index
    let x ← parseNat value
    let bs ← readData data
    let a ← parseNat attrIndex
    let r ← readAttr replacement
    let as ← if attrs == "nil" then pure none else some <$> (attrs.splitOn ",").tail.mapM readAttr
    let p : ProcInst := ⟨target, bs⟩
    let q := procInstCopy p
    let e : StartElement := ⟨⟨space, localPart⟩, as⟩
    let c := startElementCopy e
    let (lhs, rhs) := attrViews e c a r false
    let (lhs', rhs') := attrViews e c a r true
    let fields := byteViews (commentCopy bs) i x ++ byteViews (directiveCopy bs) i x ++
      [q.target] ++ byteViews ⟨p.inst, q.inst⟩ i x ++
      [showName (startElementEnd e).name, showName c.name] ++
      ([c.attrs, lhs.attrs, rhs.attrs, lhs'.attrs, rhs'.attrs].map showAttrs)
    stdout.putStrLn (String.intercalate " " fields)
