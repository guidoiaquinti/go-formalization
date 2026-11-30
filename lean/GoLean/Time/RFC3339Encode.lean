import GoLean.Time.FormatAppend
import GoLean.Time.LocalFields

namespace GoLean.Time

private def put (b : ByteAppend) (n : Nat) : ByteAppend :=
  let next := b.visible ++ [n]
  let shared := b.shared && next.length ≤ b.backing.length
  ⟨next, if shared then next ++ b.backing.drop next.length else b.backing, shared⟩

def appendRFC3339 (width : Nat) (t : LocalFieldsInput) (b : ByteAppend) (nanos : Bool) : ByteAppend :=
  let (_, offset, abs) := timeLocAbs t
  let (y,m,d) := dateFromAbsoluteDays width (BitVec.ofNat 64 (absoluteDays abs))
  let (h,min,s) := absoluteClock abs
  let b := appendInteger b y 4
  let b := appendInteger (put b 45) m 2
  let b := appendInteger (put b 45) (Int.ofNat d) 2
  let b := appendInteger (put b 84) (Int.ofNat h) 2
  let b := appendInteger (put b 58) (Int.ofNat min) 2
  let b := appendInteger (put b 58) (Int.ofNat s) 2
  let b := if nanos then appendNanoseconds b (clockNsec t.clock) (589859 : BitVec 32) else b
  if offset == 0 then put b 90
  else
    let zone := offset.tdiv 60
    let b := appendInteger (put b (if zone < 0 then 45 else 43)) (Int.ofNat (zone.natAbs/60)) 2
    appendInteger (put b 58) (Int.ofNat (zone.natAbs%60)) 2

structure StrictText where
  buffer : ByteAppend
  failure : Option String

def appendStrictRFC3339 (width : Nat) (t : LocalFieldsInput) (b : ByteAppend) : StrictText :=
  let rendered := appendRFC3339 width t b true
  let year := timeYear width t
  let offset := (timeLocAbs t).2.1
  if year < 0 || year > 9999 then ⟨rendered,some "year outside of range [0,9999]"⟩
  else if (offset.tdiv 3600).natAbs ≥ 24 then ⟨rendered,some "timezone hour outside of range [0,23]"⟩
  else ⟨rendered,none⟩

def timeAppendTo (width : Nat) (t : LocalFieldsInput) (b : ByteAppend) (prefixText : String) :
    ByteAppend × Except String (List Nat) :=
  let strict := appendStrictRFC3339 width t b
  (strict.buffer, match strict.failure with
    | some message => .error (prefixText ++ message)
    | none => .ok strict.buffer.visible)

def timeAppendText (width : Nat) (t : LocalFieldsInput) (b : ByteAppend) :=
  timeAppendTo width t b "Time.AppendText: "

private def emptyBuffer : ByteAppend := ⟨[],[],true⟩

def timeMarshalText (width : Nat) (t : LocalFieldsInput) : Except String (List Nat) :=
  (timeAppendTo width t emptyBuffer "Time.MarshalText: ").2

def timeMarshalJSON (width : Nat) (t : LocalFieldsInput) : Except String (List Nat) :=
  let r := appendStrictRFC3339 width t (put emptyBuffer 34)
  match r.failure with
  | some err => .error ("Time.MarshalJSON: " ++ err)
  | none => .ok (r.buffer.visible ++ [34])

private def epoch : LocalFieldsInput := ⟨⟨0,62135596800⟩,true,none,⟨"UTC",0⟩⟩
private def ascii (s : String) := s.toUTF8.data.toList.map UInt8.toNat

theorem appendRFC3339_epoch : (appendRFC3339 64 epoch emptyBuffer false).visible =
    ascii "1970-01-01T00:00:00Z" := by decide

theorem appendStrictRFC3339_epoch : (appendStrictRFC3339 64 epoch emptyBuffer).failure = none :=
  by decide

theorem timeAppendTo_epoch : (timeAppendTo 64 epoch emptyBuffer "custom").2.toOption =
    some (ascii "1970-01-01T00:00:00Z") := by decide

theorem timeAppendText_epoch : (timeAppendText 64 epoch emptyBuffer).2.toOption =
    some (ascii "1970-01-01T00:00:00Z") := by decide

theorem timeMarshalText_epoch : (timeMarshalText 64 epoch).toOption = some (ascii "1970-01-01T00:00:00Z") :=
  by decide

theorem timeMarshalJSON_epoch : (timeMarshalJSON 64 epoch).toOption = some (ascii "\"1970-01-01T00:00:00Z\"") :=
  by decide

end GoLean.Time
