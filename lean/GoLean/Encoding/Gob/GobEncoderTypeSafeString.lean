import GoLean.Encoding.Gob.GobEncoderTypeString

namespace GoLean.Encoding.Gob

abbrev GobEncoderSeen := Int → Option Bool

/-- Go 1.27.0 encoding/gob/type.go:342–344. The descriptor returns its
name without reading or writing the caller's seen map. The result carries
the same optional map state, including a nil map. -/
def gobEncoderTypeSafeString (descriptor : GobEncoderDisplayDescriptor)
    (seen : Option GobEncoderSeen) : List UInt8 × Option GobEncoderSeen :=
  (gobEncoderTypeString descriptor, seen)

theorem gobEncoderTypeSafeString_name_and_state (name : List UInt8) (typeId : Int)
    (seen : Option GobEncoderSeen) :
    gobEncoderTypeSafeString ⟨name, typeId⟩ seen = (name, seen) := rfl

end GoLean.Encoding.Gob
