namespace GoLean.Time

def containsDotDot : List Nat → Bool
  | a :: b :: rest => (a == 46 && b == 46) || containsDotDot (b :: rest)
  | _ => false

def gorootZoneSource (root : List Nat) : Option (List Nat) :=
  if root.isEmpty then none
  else some (root ++ "/lib/time/zoneinfo.zip".toUTF8.data.toList.map UInt8.toNat)

theorem containsDotDot_adjacent : containsDotDot [65,46,46,66] = true := rfl

theorem gorootZoneSource_empty : gorootZoneSource [] = none := rfl

end GoLean.Time
