namespace GoLean.Encoding.Json

private def delimOrWhitespace (b : Nat) : Bool :=
  b == 44 || b == 58 || b == 32 || b == 10 || b == 13 || b == 9

-- The unread suffix is the one produced after PeekKind has populated the buffer.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L382-L388
def countNextDelimWhitespace (unread : List Nat) : Nat :=
  (unread.takeWhile delimOrWhitespace).length

theorem countNextDelimWhitespace_comma (rest : List Nat) :
    countNextDelimWhitespace (44 :: rest) = countNextDelimWhitespace rest + 1 := rfl

theorem countNextDelimWhitespace_value (rest : List Nat) :
    countNextDelimWhitespace (120 :: rest) = 0 := rfl

end GoLean.Encoding.Json
