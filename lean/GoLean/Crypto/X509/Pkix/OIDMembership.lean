import GoLean.Slices.Equal

namespace GoLean.Crypto.X509.Pkix

-- ObjectIdentifier is a slice of signed Go ints. Only equality is used, so
-- embedding arcs into Int preserves comparisons at either Go int width.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/asn1/asn1.go#L225-L231
-- https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L20-L30
private def equalOID (a b : List Int) : Bool :=
  GoLean.Slices.sliceEqual (· == ·) a b

-- The input projects each attribute onto Type. Value is never read.
-- https://github.com/golang/go/blob/go1.27.0/src/crypto/x509/pkix/pkix.go#L296-L305
def oidInAttributeTypeAndValue (oid : List Int) : List (List Int) → Bool
  | [] => false
  | first :: rest => equalOID first oid || oidInAttributeTypeAndValue oid rest

theorem oidInAttributeTypeAndValue_iff_mem (oid : List Int) (attributeTypes : List (List Int)) :
    oidInAttributeTypeAndValue oid attributeTypes = true ↔ oid ∈ attributeTypes := by
  induction attributeTypes with
  | nil => simp [oidInAttributeTypeAndValue]
  | cons first rest ih =>
    rw [oidInAttributeTypeAndValue, Bool.or_eq_true, equalOID, GoLean.Slices.sliceEqual_spec,
      ih, List.mem_cons, eq_comm (a := first) (b := oid)]

end GoLean.Crypto.X509.Pkix
