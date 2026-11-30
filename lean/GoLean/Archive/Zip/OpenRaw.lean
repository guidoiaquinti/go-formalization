import GoLean.Archive.Zip.DataOffset

namespace GoLean.Archive.Zip

/-- The section's base and length for representable nonnegative ranges.
    Header decoding is shared with DataOffset. -/
def fileOpenRaw (headerOffset size : Nat) (header : List (BitVec 8))
    (readFailed : Bool) : Except DataOffsetError (Nat × Nat) :=
  match fileFindBodyOffset header readFailed with
  | .error err => .error err
  | .ok body => .ok (headerOffset + body, size)

theorem fileOpenRaw_error (headerOffset size : Nat) (header : List (BitVec 8))
    (readFailed : Bool) (err : DataOffsetError)
    (failed : fileFindBodyOffset header readFailed = .error err) :
    fileOpenRaw headerOffset size header readFailed = .error err := by
  simp [fileOpenRaw, failed]

theorem fileOpenRaw_section (headerOffset size : Nat) (header : List (BitVec 8))
    (body : Nat) (found : fileFindBodyOffset header false = .ok body) :
    fileOpenRaw headerOffset size header false = .ok (headerOffset + body, size) := by
  simp [fileOpenRaw, found]

end GoLean.Archive.Zip
