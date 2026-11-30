import GoLean.Time.LocationLookup

namespace GoLean.Time

def fixedZone (name : List Nat) (offset : Int) : LocationData :=
  let zone := LookupZone.mk name offset false
  let alpha : Int := -9223372036854775808
  let omega : Int := 9223372036854775807
  ⟨name,[zone],[⟨alpha,0⟩],some ⟨zone,alpha,omega⟩,[]⟩

def fixedZonePublic (name : List Nat) (offset : Int) : LocationData × Bool :=
  let hour := offset.tdiv 3600
  let cached := name.isEmpty && (-12 ≤ hour && hour ≤ 14) && offset == hour*3600
  (fixedZone name offset,cached)

theorem fixedZone_hasSingleTransition (n : List Nat) (offset : Int) :
    (fixedZone n offset).transitions.length = 1 := rfl

theorem fixedZonePublic_edge :
    (fixedZonePublic [] 50400).2 = true ∧ (fixedZonePublic [] 54000).2 = false := by decide

end GoLean.Time
