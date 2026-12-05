namespace GoLean.Encoding.Gob

structure WireTypeDisplayNames where
  arrayName : Option (List UInt8)
  sliceName : Option (List UInt8)
  structName : Option (List UInt8)
  mapName : Option (List UInt8)
  gobEncoderName : Option (List UInt8)
  binaryMarshalerName : Option (List UInt8)
  textMarshalerName : Option (List UInt8)

private def unknownWireType : List UInt8 := "unknown type".toUTF8.data.toList

/-- Go 1.27.0 encoding/gob/type.go:663–685. Choose the first present
local descriptor field and return its declared name bytes verbatim. -/
def wireTypeString (receiver : Option WireTypeDisplayNames) : List UInt8 :=
  match receiver with
  | none => unknownWireType
  | some names =>
    (names.arrayName <|> names.sliceName <|> names.structName <|> names.mapName <|>
      names.gobEncoderName <|> names.binaryMarshalerName <|> names.textMarshalerName).getD unknownWireType

theorem wireTypeString_nil : wireTypeString none = "unknown type".toUTF8.data.toList := rfl

theorem wireTypeString_first (names : WireTypeDisplayNames) :
    wireTypeString (some names) =
      ([names.arrayName, names.sliceName, names.structName, names.mapName, names.gobEncoderName,
        names.binaryMarshalerName, names.textMarshalerName].findSome? id).getD
        "unknown type".toUTF8.data.toList := by
  rcases names with ⟨arrayName, sliceName, structName, mapName, gobEncoderName,
    binaryMarshalerName, textMarshalerName⟩
  cases arrayName <;> try rfl
  cases sliceName <;> try rfl
  cases structName <;> try rfl
  cases mapName <;> try rfl
  cases gobEncoderName <;> try rfl
  cases binaryMarshalerName <;> try rfl
  cases textMarshalerName <;> rfl

end GoLean.Encoding.Gob
