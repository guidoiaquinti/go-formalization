namespace GoLean.Archive.Zip

structure CreateRequest where
  name : List Nat
  method : Nat
  deriving DecidableEq

/-- Go 1.27.0 src/archive/zip/writer.go:239–245. Create supplies a fresh
    zero-initialized header with Name and Method populated and forwards
    CreateHeader's results. The callback consumes the two populated fields. -/
def writerCreate (name : List Nat) (createHeader : CreateRequest → α) : α :=
  createHeader ⟨name, 8⟩

theorem writerCreate_forwards (name : List Nat) (createHeader : CreateRequest → α) :
    writerCreate name createHeader = createHeader ⟨name, 8⟩ := rfl

end GoLean.Archive.Zip
