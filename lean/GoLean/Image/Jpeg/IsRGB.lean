namespace GoLean.Image.Jpeg

/-- Go 1.27.0 image/jpeg/reader.go:745–755. Component identifiers
and the Adobe transform are bytes. -/
def isRGB (jfif adobeValid : Bool) (transform r g b : UInt8) : Bool :=
  if jfif then false
  else if adobeValid && transform == 0 then true
  else r == 82 && g == 71 && b == 66

theorem isRGB_jfif (adobeValid : Bool) (transform r g b : UInt8) :
    isRGB true adobeValid transform r g b = false := rfl

theorem isRGB_adobeUnknown (r g b : UInt8) :
    isRGB false true 0 r g b = true := rfl

end GoLean.Image.Jpeg
