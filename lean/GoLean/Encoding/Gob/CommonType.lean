namespace GoLean.Encoding.Gob

structure CommonType where
  nameBytes : List UInt8
  typeId : Int

def commonId (t : CommonType) : Int := t.typeId

def commonSetId (t : CommonType) (id : Int) : CommonType := {t with typeId := id}

def commonName (t : CommonType) : List UInt8 := t.nameBytes

def commonString (t : CommonType) : List UInt8 := t.nameBytes

/-- Returns the stored bytes without changing the supplied recursion-tracking map. -/
def commonSafeString (t : CommonType) (seen : Option (List (Int × Bool))) :
    List UInt8 × Option (List (Int × Bool)) :=
  (t.nameBytes, seen)

theorem commonId_setId (t : CommonType) (id : Int) : commonId (commonSetId t id) = id := rfl
theorem commonSetId_preservesName (t : CommonType) (id : Int) :
    (commonSetId t id).nameBytes = t.nameBytes := rfl
theorem commonName_bytes (t : CommonType) : commonName t = t.nameBytes := rfl
theorem commonString_bytes (t : CommonType) : commonString t = t.nameBytes := rfl
theorem commonSafeString_preservesSeen (t : CommonType) (seen : Option (List (Int × Bool))) :
    commonSafeString t seen = (t.nameBytes, seen) := rfl

end GoLean.Encoding.Gob
