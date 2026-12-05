import GoLean.Image.Jpeg.RawTransfer

namespace GoLean.Image.Jpeg

/-- Go 1.27.0 image/jpeg/reader.go:476–523. Only the first twelve
scratch bytes participate in these handlers. -/
structure DecoderMarkers where
  bits : HuffmanBits
  scratch : Array Nat
  restartInterval : Nat
  jfif : Bool
  adobeValid : Bool
  adobeTransform : Nat

private def readMarker (s : DecoderMarkers) (size : Nat) :
    Option ByteError × DecoderMarkers :=
  let (err, header, bits) := readFull s.bits (s.scratch.extract 0 size)
  (err, { s with bits, scratch := header ++ s.scratch.extract size s.scratch.size })

private def skipMarker (s : DecoderMarkers) (size : Nat) :
    Option ByteError × DecoderMarkers :=
  let (err, bits) := ignore s.bits size
  (err, { s with bits })

def processDRI (s : DecoderMarkers) (size : Nat) :
    Bool × Option ByteError × DecoderMarkers :=
  if size != 2 then (true, none, s)
  else
    let (err, next) := readMarker s 2
    if err.isSome then (false, err, next)
    else (false, none, { next with restartInterval := next.scratch[0]! * 256 + next.scratch[1]! })

def processApp0Marker (s : DecoderMarkers) (size : Nat) :
    Option ByteError × DecoderMarkers :=
  if size < 5 then skipMarker s size
  else
    let (err, next) := readMarker s 5
    if err.isSome then (err, next)
    else
      let next := { next with jfif := next.scratch.extract 0 5 == #[74, 70, 73, 70, 0] }
      if size > 5 then skipMarker next (size - 5) else (none, next)

def processApp14Marker (s : DecoderMarkers) (size : Nat) :
    Option ByteError × DecoderMarkers :=
  if size < 12 then skipMarker s size
  else
    let (err, next) := readMarker s 12
    if err.isSome then (err, next)
    else
      let next := if next.scratch.extract 0 5 == #[65, 100, 111, 98, 101] then
                    { next with adobeValid := true, adobeTransform := next.scratch[11]! }
                  else next
      if size > 12 then skipMarker next (size - 12) else (none, next)

theorem processDRI_badLength (s : DecoderMarkers) (n : Nat) (h : n ≠ 2) :
    processDRI s n = (true, none, s) := by simp [processDRI, h]

theorem processApp0Marker_short (s : DecoderMarkers) (n : Nat) (h : n < 5) :
    (processApp0Marker s n).2.jfif = s.jfif := by simp [processApp0Marker, h, skipMarker]

theorem processApp14Marker_short (s : DecoderMarkers) (n : Nat) (h : n < 12) :
    (processApp14Marker s n).2.adobeTransform = s.adobeTransform := by
  simp [processApp14Marker, h, skipMarker]

end GoLean.Image.Jpeg
