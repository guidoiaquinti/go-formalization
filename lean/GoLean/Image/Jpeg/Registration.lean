import GoLean.Image.FormatDispatch

namespace GoLean.Image.Jpeg

/-- Go 1.27.0 image/jpeg/reader.go:835–837. The name tag 1 denotes
"jpeg"; the two true fields denote the Decode and DecodeConfig callbacks. -/
def registeredJPEG (codecs : List GoLean.Image.Codec) : List GoLean.Image.Codec :=
  GoLean.Image.registerFormat codecs ⟨1,[255,216],true,true,false⟩

theorem registeredJPEG_signature :
    (registeredJPEG []).map (fun c => (c.magic,c.decode,c.config)) =
      [([255,216],true,true)] := rfl

end GoLean.Image.Jpeg
