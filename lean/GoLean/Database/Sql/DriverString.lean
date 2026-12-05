namespace GoLean.Database.Sql.Driver

inductive StringInput where
  | text (data : List Nat)
  | bytes (data : Option (List Nat))
  | formatted (data : List Nat)

inductive StringResult where
  | text (data : List Nat)
  | bytes (data : Option (List Nat))

/-- The non-passthrough branch takes the output of the delegated formatter. -/
def convertString : StringInput → StringResult
  | .text data | .formatted data => .text data
  | .bytes data => .bytes data

theorem convertString_bytes (data : Option (List Nat)) :
    convertString (.bytes data) = .bytes data := rfl

theorem convertString_formatted (data : List Nat) :
    convertString (.formatted data) = .text data := rfl

end GoLean.Database.Sql.Driver
