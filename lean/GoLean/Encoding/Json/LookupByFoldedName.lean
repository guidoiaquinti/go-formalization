import GoLean.Encoding.Json.NameFold

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/fields.go:63–65.
Unique keys represent the map. A missing or nil bucket is none. -/
def lookupByFoldedName (buckets : List (List Nat × Option (List α)))
    (name : List Nat) : Option (List α) :=
  let key := NameFold.foldName name
  (buckets.find? (fun entry => entry.1 == key)).bind Prod.snd

theorem lookupByFoldedName_emptyMap (name : List Nat) :
    lookupByFoldedName ([] : List (List Nat × Option (List α))) name = none := rfl

theorem lookupByFoldedName_delimiters (a b : α) :
    lookupByFoldedName [([65, 66], some [a, b])] [65, 45, 98, 95] =
      some [a, b] := rfl

end GoLean.Encoding.Json
