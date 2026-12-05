namespace GoLean.Image.Jpeg

/-- Buffer cursor and Huffman bits in Go 1.27.0 image/jpeg/reader.go:181–194.
The consumed byte count is at most the cursor, and the words are uint32. -/
structure UnreadState where
  cursor : Nat
  unreadable : Nat
  accumulator : UInt32
  count : Nat
  mask : UInt32

def unreadByteStuffedByte (s : UnreadState) : UnreadState :=
  let rewound := { s with cursor := s.cursor - s.unreadable, unreadable := 0 }
  if s.count < 8 then rewound
  else { rewound with accumulator := s.accumulator >>> 8, count := s.count - 8,
                        mask := s.mask >>> 8 }

theorem unreadByteStuffedByte_buffer (s : UnreadState) :
    (unreadByteStuffedByte s).cursor = s.cursor - s.unreadable ∧
    (unreadByteStuffedByte s).unreadable = 0 := by
  unfold unreadByteStuffedByte
  split <;> exact ⟨rfl, rfl⟩

end GoLean.Image.Jpeg
