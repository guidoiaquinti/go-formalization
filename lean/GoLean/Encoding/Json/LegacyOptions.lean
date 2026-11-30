namespace GoLean.Encoding.Json

private def boolOption (flag : Nat) (value : Bool) : Nat :=
  if value then flag + 1 else flag

-- Go 1.27.0 encoding/json/v2_options.go:272–553 and
-- internal/jsonflags/flags.go. Legacy boolean IDs are successive bit masks;
-- bit zero stores the common truth value.
def callMethodsWithLegacySemantics := boolOption (2^30)
def formatByteArrayAsArray := boolOption (2^31)
def formatBytesWithLegacySemantics := boolOption (2^32)
def formatDurationAsNano := boolOption (2^33)
def matchCaseSensitiveDelimiter := boolOption (2^34)
def mergeWithLegacySemantics := boolOption (2^35)
def omitEmptyWithLegacySemantics := boolOption (2^36)
def parseBytesWithLooseRFC4648 := boolOption (2^37)
def parseTimeWithLooseRFC3339 := boolOption (2^38)
def reportErrorsWithLegacySemantics := boolOption (2^39)
def stringifyWithLegacySemantics := boolOption (2^40)
def unmarshalAnyWithRawNumber := boolOption (2^41)
def unmarshalArrayFromAnyLength := boolOption (2^42)

private def defaultV1Flags : Nat :=
  (2^1 + 2^2 + 2^5 + 2^9 + 2^10) +
  (2^19 + 2^20 + 2^21 + 2^23) +
  (2^30 + 2^31 + 2^32 + 2^33 + 2^34 + 2^35 + 2^36 + 2^37 + 2^38 + 2^39 + 2^40 + 2^42)

/-- Go 1.27.0 encoding/json/v2_options.go:233–235. The initialized defaults
    have identical presence and value words. Go tests the shared pointer. -/
def defaultOptionsV1 : Nat × Nat := (defaultV1Flags, defaultV1Flags)

theorem defaultOptionsV1_words : defaultOptionsV1.1 = defaultOptionsV1.2 := rfl

theorem callMethodsWithLegacySemantics_bits :
    callMethodsWithLegacySemantics false = 1073741824 ∧
    callMethodsWithLegacySemantics true = 1073741825 := ⟨rfl, rfl⟩

theorem formatByteArrayAsArray_bits :
    formatByteArrayAsArray false = 2147483648 ∧
    formatByteArrayAsArray true = 2147483649 := ⟨rfl, rfl⟩

theorem formatBytesWithLegacySemantics_bits :
    formatBytesWithLegacySemantics false = 4294967296 ∧
    formatBytesWithLegacySemantics true = 4294967297 := ⟨rfl, rfl⟩

theorem formatDurationAsNano_bits :
    formatDurationAsNano false = 8589934592 ∧
    formatDurationAsNano true = 8589934593 := ⟨rfl, rfl⟩

theorem matchCaseSensitiveDelimiter_bits :
    matchCaseSensitiveDelimiter false = 17179869184 ∧
    matchCaseSensitiveDelimiter true = 17179869185 := ⟨rfl, rfl⟩

theorem mergeWithLegacySemantics_bits :
    mergeWithLegacySemantics false = 34359738368 ∧
    mergeWithLegacySemantics true = 34359738369 := ⟨rfl, rfl⟩

theorem omitEmptyWithLegacySemantics_bits :
    omitEmptyWithLegacySemantics false = 68719476736 ∧
    omitEmptyWithLegacySemantics true = 68719476737 := ⟨rfl, rfl⟩

theorem parseBytesWithLooseRFC4648_bits :
    parseBytesWithLooseRFC4648 false = 137438953472 ∧
    parseBytesWithLooseRFC4648 true = 137438953473 := ⟨rfl, rfl⟩

theorem parseTimeWithLooseRFC3339_bits :
    parseTimeWithLooseRFC3339 false = 274877906944 ∧
    parseTimeWithLooseRFC3339 true = 274877906945 := ⟨rfl, rfl⟩

theorem reportErrorsWithLegacySemantics_bits :
    reportErrorsWithLegacySemantics false = 549755813888 ∧
    reportErrorsWithLegacySemantics true = 549755813889 := ⟨rfl, rfl⟩

theorem stringifyWithLegacySemantics_bits :
    stringifyWithLegacySemantics false = 1099511627776 ∧
    stringifyWithLegacySemantics true = 1099511627777 := ⟨rfl, rfl⟩

theorem unmarshalAnyWithRawNumber_bits :
    unmarshalAnyWithRawNumber false = 2199023255552 ∧
    unmarshalAnyWithRawNumber true = 2199023255553 := ⟨rfl, rfl⟩

theorem unmarshalArrayFromAnyLength_bits :
    unmarshalArrayFromAnyLength false = 4398046511104 ∧
    unmarshalArrayFromAnyLength true = 4398046511105 := ⟨rfl, rfl⟩

end GoLean.Encoding.Json
