import GoLean.Time.LocationLookup

namespace GoLean.Time

def findZone (zones : List LookupZone) (name : List Nat) (offset : Int) (daylight : Bool) : Int :=
  ((zones.findIdx? fun z => z.name == name && z.offset == offset && z.daylight == daylight).map
    Int.ofNat).getD (-1)

structure ErrorField where
  bytes : List Nat
  copied : Bool

structure ParseErrorFields where
  layout : ErrorField
  value : ErrorField
  layoutElem : ErrorField
  valueElem : ErrorField
  message : ErrorField

def newParseError (layout value layoutElem valueElem message : List Nat) : ParseErrorFields :=
  ⟨⟨layout,false⟩, ⟨value,!value.isEmpty⟩, ⟨layoutElem,false⟩, ⟨valueElem,!valueElem.isEmpty⟩, ⟨message,false⟩⟩

theorem findZone_first :
    findZone [⟨[65],3600,true⟩,⟨[65],3600,false⟩,⟨[65],3600,false⟩] [65] 3600 false = 1 := rfl

theorem newParseError_onlyValues :
    let e := newParseError [1] [2] [3] [] [5]
    e.layout.copied = false ∧ e.value.copied = true ∧ e.valueElem.copied = false := ⟨rfl,rfl,rfl⟩

end GoLean.Time
