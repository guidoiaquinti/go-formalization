namespace GoLean.Archive.Zip

inductive InitialZipCodec where
  | storeWriter
  | flateWriter
  | storeReader
  | flateReader
  deriving DecidableEq

def InitialZipCodec.code : InitialZipCodec → Nat
  | .storeWriter => 1
  | .flateWriter => 2
  | .storeReader => 3
  | .flateReader => 4

/-- Go 1.27.0 archive/zip/register.go:109–115. Empty package variables
    gain exactly these four bindings when initialization runs. -/
def initZipRegistries : List (Nat × InitialZipCodec) × List (Nat × InitialZipCodec) :=
  ([(0, .storeWriter), (8, .flateWriter)], [(0, .storeReader), (8, .flateReader)])

theorem initZipRegistries_deflate :
    initZipRegistries.1.lookup 8 = some .flateWriter ∧
      initZipRegistries.2.lookup 8 = some .flateReader := ⟨rfl, rfl⟩

end GoLean.Archive.Zip
