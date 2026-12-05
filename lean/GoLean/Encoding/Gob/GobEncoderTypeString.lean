namespace GoLean.Encoding.Gob

structure GobEncoderDisplayDescriptor where
  nameBytes : List UInt8
  typeId : Int

/-- Go 1.27.0 encoding/gob/type.go:346. The descriptor string is its
stored name. Go strings are represented as byte lists. -/
def gobEncoderTypeString (descriptor : GobEncoderDisplayDescriptor) : List UInt8 :=
  descriptor.nameBytes

theorem gobEncoderTypeString_name (name : List UInt8) (typeId : Int) :
    gobEncoderTypeString ⟨name, typeId⟩ = name := rfl

end GoLean.Encoding.Gob
