namespace GoLean.Encoding.Gob

private def overflowPrefix : List UInt8 := "value for \"".toUTF8.data.toList
private def overflowSuffix : List UInt8 := "\" out of range".toUTF8.data.toList

/-- Error-message bytes from Go 1.27.0, encoding/gob/decode.go:108–110. -/
def overflowMessage (name : List UInt8) : List UInt8 :=
  overflowPrefix ++ name ++ overflowSuffix

theorem overflowMessage_bytes (name : List UInt8) :
    overflowMessage name =
      [118, 97, 108, 117, 101, 32, 102, 111, 114, 32, 34] ++
        name ++ [34, 32, 111, 117, 116, 32, 111, 102, 32, 114, 97, 110, 103, 101] := rfl

/-- The wrapper always contributes 25 bytes and leaves the name bytes intact. -/
theorem overflowMessage_length (name : List UInt8) :
    (overflowMessage name).length = name.length + 25 := by
  simp [overflowMessage, List.length_append, show overflowPrefix.length = 11 by decide,
    show overflowSuffix.length = 14 by decide]
  omega

theorem overflowMessage_name (name : List UInt8) :
    ((overflowMessage name).drop 11).take name.length = name := by
  rw [overflowMessage, List.append_assoc, ← show overflowPrefix.length = 11 by decide,
    List.drop_left, List.take_left]

end GoLean.Encoding.Gob
