namespace GoLean.Encoding.Json.OptionFlags

private def boolFlag (index : Nat) (enabled : Bool) : Nat :=
  2 ^ index + (if enabled then 1 else 0)

def stringifyNumbers := boolFlag 18
def deterministic := boolFlag 19
def formatNilMapAsNull := boolFlag 20
def formatNilSliceAsNull := boolFlag 21
def omitZeroStructFields := boolFlag 22
def matchCaseInsensitiveNames := boolFlag 23
def rejectUnknownMembers := boolFlag 24

/-- The pinned default V2 options specify all compatibility flags as false. -/
def defaultOptionsV2 : Nat × Nat :=
  (([1,2,5,9,10,19,20,21,23,30,31,32,33,34,35,36,37,38,39,40,42].map (2 ^ ·)).sum, 0)

theorem stringifyNumbers_on : stringifyNumbers true = 262145 := rfl
theorem deterministic_on : deterministic true = 524289 := rfl
theorem formatNilMapAsNull_on : formatNilMapAsNull true = 1048577 := rfl
theorem formatNilSliceAsNull_off : formatNilSliceAsNull false = 2097152 := rfl
theorem omitZeroStructFields_on : omitZeroStructFields true = 4194305 := rfl
theorem matchCaseInsensitiveNames_off : matchCaseInsensitiveNames false = 8388608 := rfl
theorem rejectUnknownMembers_on : rejectUnknownMembers true = 16777217 := rfl
theorem defaultOptionsV2_false : defaultOptionsV2.2 = 0 := rfl

end GoLean.Encoding.Json.OptionFlags
