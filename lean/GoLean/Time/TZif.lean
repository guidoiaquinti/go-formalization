import GoLean.Time.TZRules

namespace GoLean.Time

-- Go 1.27.0 src/time/zoneinfo_read.go:118–350. Counts and their
-- derived section widths are bounded in the checked profile.
structure TZifCounts where
  utc : Nat
  standard : Nat
  leap : Nat
  transitions : Nat
  zones : Nat
  abbr : Nat

structure TZifZone where
  offset : Int
  dst : Bool
  name : List Nat

structure TZifTransition where
  seconds : Int
  zone : Nat
  standard : Bool
  utc : Bool

inductive CachedTZifZone where
  | existing (index : Nat)
  | synthesized (zone : TZifZone)

structure TZifLocation where
  name : List Nat
  zones : List TZifZone
  transitions : List TZifTransition
  extension : List Nat
  cache : Option (Int × Int × CachedTZifZone)

private def be (a : Array Nat) (offset width : Nat) : Nat :=
  (a.extract offset (offset + width)).foldl (fun n b => n * 256 + b) 0

private def counts (a : Array Nat) (offset : Nat) : Option TZifCounts :=
  if offset + 24 > a.size then none else some
    ⟨be a offset 4, be a (offset + 4) 4, be a (offset + 8) 4,
      be a (offset + 12) 4, be a (offset + 16) 4, be a (offset + 20) 4⟩

private def payloadSize (c : TZifCounts) (width : Nat) : Nat :=
  c.transitions * (width + 1) + c.zones * 6 + c.abbr +
    c.leap * (width + 4) + c.standard + c.utc

private def alpha : Int := -9223372036854775808
private def omega : Int := 9223372036854775807

private def cached (now : Int) (zones : List TZifZone) (extension : List Nat) :
    List TZifTransition → Option (Int × Int × CachedTZifZone)
  | [] => none
  | t :: rest =>
    if t.seconds ≤ now && (rest.head?.all (fun next => now < next.seconds)) then
      match rest with
      | next :: _ => some (t.seconds, next.seconds, .existing t.zone)
      | [] =>
        match tzset 64 extension t.seconds now with
        | none => some (t.seconds, omega, .existing t.zone)
        | some selection =>
          let index := zones.findIdx? fun z =>
            z.name == selection.name && z.offset == selection.offset && z.dst == selection.daylight
          let zone := match index with
            | some idx => .existing idx
            | none => .synthesized ⟨selection.offset, selection.daylight, selection.name⟩
          some (selection.first, selection.stop, zone)
    else cached now zones extension rest

private def parsePayload (a : Array Nat) (offset width : Nat) (c : TZifCounts)
    (name : List Nat) (now : Int) : Option TZifLocation := do
  if c.zones == 0 || offset + payloadSize c width > a.size then none else
    let indices := offset + c.transitions * width
    let zoneStart := indices + c.transitions
    let abbrStart := zoneStart + c.zones * 6
    let abbr := a.extract abbrStart (abbrStart + c.abbr)
    let standard := abbrStart + c.abbr + c.leap * (width + 4)
    let utc := standard + c.standard
    let trailing := (a.extract (utc + c.utc) a.size).toList
    let extension :=
      if trailing.length > 2 && trailing.head? == some 10 && trailing.getLast? == some 10
      then (trailing.drop 1).take (trailing.length - 2) else []
    let zones ← (List.range c.zones).mapM fun i =>
      let start := zoneStart + i * 6
      let index := a[start+5]!
      if index ≥ c.abbr then none
      else some ⟨(BitVec.ofNat 32 (be a start 4)).toInt, a[start+4]! != 0,
        ((abbr.extract index abbr.size).toList.takeWhile (· != 0))⟩
    let tx ← (List.range c.transitions).mapM fun i =>
      let z := a[indices + i]!
      if z ≥ zones.length then none
      else
        let word := be a (offset + i * width) width
        let sec := if width == 4 then (BitVec.ofNat 32 word).toInt else (BitVec.ofNat 64 word).toInt
        some ⟨sec, z, i < c.standard && a[standard+i]! != 0, i < c.utc && a[utc+i]! != 0⟩
    let tx := if tx.isEmpty then [⟨alpha, 0, false, false⟩] else tx
    some ⟨name, zones, tx, extension, cached now zones extension tx⟩

def loadLocationFromTZData (name : List Nat) (data : Array Nat) (now : Int) : Option TZifLocation := do
  if data.size < 44 || (data.extract 0 4).toList != [84, 90, 105, 102] then none
  else
    let header ← counts data 20
    let version := data[4]!
    if version == 0 then parsePayload data 44 4 header name now
    else if version == 50 || version == 51 then
      let offset := 44 + payloadSize header 4 + 20
      let full ← counts data offset
      parsePayload data (offset + 24) 8 full name now
    else none

theorem loadLocationFromTZData_short (name : List Nat) (data : Array Nat) (now : Int)
    (short : data.size < 44) : loadLocationFromTZData name data now = none := by
  simp [loadLocationFromTZData, short]

end GoLean.Time
