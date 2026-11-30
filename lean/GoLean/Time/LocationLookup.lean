import GoLean.Time.TZRules

namespace GoLean.Time

structure LookupZone where
  name : List Nat
  offset : Int
  daylight : Bool

structure Transition where
  whenSec : Int
  index : Nat

structure LookupCache where
  zone : LookupZone
  first : Int
  stop : Int

structure LocationData where
  name : List Nat
  zones : List LookupZone
  transitions : List Transition
  cache : Option LookupCache
  extension : List Nat

private def utcZone : LookupZone := ⟨[85,84,67],0,false⟩
private def utcLocation : LocationData := ⟨utcZone.name,[],[],none,[]⟩
private def alpha : Int := -9223372036854775808
private def omega : Int := 9223372036854775807

def locationGet (ref : Option (Nat × LocationData)) : Nat × LocationData :=
  ref.getD (1,utcLocation)

def locationString (ref : Option (Nat × LocationData)) : List Nat :=
  (locationGet ref).2.name

def firstZoneUsed (loc : LocationData) : Bool :=
  loc.transitions.any (fun t => t.index == 0)

private def zone (l : LocationData) (i : Nat) : LookupZone :=
  l.zones[i]?.getD utcZone

def lookupFirstZone (loc : LocationData) : Nat :=
  if !firstZoneUsed loc then 0
  else
    let prior := loc.transitions.head?.bind fun t =>
      if (zone loc t.index).daylight then
        (List.range t.index).reverse.find? fun i => !(zone loc i).daylight
      else none
    prior.getD ((List.range loc.zones.length).find? (fun i => !(zone loc i).daylight) |>.getD 0)

private def selection (z : LookupZone) (first stop : Int) : TZSelection :=
  ⟨z.name,z.offset,first,stop,z.daylight⟩

private def mainLookup (w : Nat) (loc : LocationData) (sec : Int) : TZSelection :=
  let before := loc.transitions.takeWhile (fun t => t.whenSec ≤ sec)
  let after := loc.transitions.drop before.length
  let endSec := after.head?.map (·.whenSec) |>.getD omega
  match before.getLast? with
  | none => selection (zone loc (lookupFirstZone loc)) alpha endSec
  | some active =>
    let ordinary := selection (zone loc active.index) active.whenSec endSec
    if after.isEmpty && !loc.extension.isEmpty then
      (tzset w loc.extension active.whenSec sec).getD ordinary
    else ordinary

def locationLookup (w : Nat) (ref : Option (Nat × LocationData)) (sec : Int) : TZSelection :=
  let loc := (locationGet ref).2
  if loc.zones.isEmpty then selection utcZone alpha omega
  else
    match loc.cache with
    | some c => if c.first ≤ sec && sec < c.stop then selection c.zone c.first c.stop
      else mainLookup w loc sec
    | none => mainLookup w loc sec

def locationLookupName (w : Nat) (ref : Option (Nat × LocationData)) (name : List Nat)
    (wallSec : Int) : Option Int :=
  let loc := (locationGet ref).2
  let candidates := loc.zones.filter (fun z => z.name == name)
  let active := candidates.findSome? fun z =>
    let sec := (BitVec.ofInt 64 (wallSec-z.offset)).toInt
    let actual := locationLookup w ref sec
    if actual.name == name then some actual.offset else none
  active.orElse (fun _ => candidates.head?.map (·.offset))

theorem locationGet_nil : (locationGet none).1 = 1 := rfl
theorem locationString_nil : locationString none = [85,84,67] := rfl
theorem firstZoneUsed_empty : firstZoneUsed utcLocation = false := rfl
theorem lookupFirstZone_empty : lookupFirstZone utcLocation = 0 := rfl
theorem locationLookup_nil (w : Nat) (sec : Int) : (locationLookup w none sec).offset = 0 := rfl
theorem locationLookupName_nil (w : Nat) (name : List Nat) (sec : Int) :
    locationLookupName w none name sec = none := rfl

end GoLean.Time
