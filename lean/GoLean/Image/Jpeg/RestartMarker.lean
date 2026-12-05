import GoLean.Image.Jpeg.RawTransfer

namespace GoLean.Image.Jpeg

structure RestartState where
  bits : HuffmanBits
  first : Nat
  second : Nat

inductive RestartError where
  | badMarker | input (cause : ByteError)

private def seekRestart (expected : Nat) (s : RestartState) :
    Nat → Option RestartError × RestartState
  | 0 => (some (.input .shortInput),s)
  | fuel + 1 =>
    if s.first == 255 && s.second == expected then (none,s)
    else if s.first == 255 && s.second != 255 && s.second != 0 then (some .badMarker,s)
    else
      let overlap := s.second == 255
      let destination := if overlap then #[s.second] else #[s.first,s.second]
      let (err, window, bits) := readFull s.bits destination
      let next := if overlap then ⟨bits,255,window[0]!⟩ else ⟨bits,window[0]!,window[1]!⟩
      match err with
      | some e => (some (.input e),next)
      | none => seekRestart expected next fuel

/-- Go 1.27.0 image/jpeg/scan.go:547–578. Canonical restart marker
values are bytes 208–215. Every iteration either terminates or advances. -/
def findRST (s : RestartState) (expected : Nat) : Option RestartError × RestartState :=
  seekRestart expected s (s.bits.input.buffer.size + s.bits.input.remaining.length + 3)

theorem findRST_matching (s : RestartState) (expected : Nat)
    (first : s.first = 255) (second : s.second = expected) :
    findRST s expected = (none,s) := by
  simp [findRST, seekRestart, first, second]

end GoLean.Image.Jpeg
