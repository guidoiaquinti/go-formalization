namespace GoLean.Internal.Trace.Version

/-- Go 1.27.0 internal/trace/version/version.go. Legacy versions also
have registry entries, even though their event specification slices are nil. -/
def valid (v : BitVec 32) : Bool :=
  [11, 19, 21, 22, 23, 25, 26].contains v.toNat

theorem valid_spec (v : BitVec 32) :
    valid v = true ↔ v.toNat = 11 ∨ v.toNat = 19 ∨ v.toNat = 21 ∨ v.toNat = 22 ∨
      v.toNat = 23 ∨ v.toNat = 25 ∨ v.toNat = 26 := by
  simp [valid]

def writeHeader (v : BitVec 32) (write : String → Nat × Bool) : Nat × Bool :=
  write ("go 1." ++ toString v.toNat ++ " trace" ++ String.ofList [Char.ofNat 0, Char.ofNat 0, Char.ofNat 0])

theorem writeHeader_spec (v : BitVec 32) (write : String → Nat × Bool) :
    writeHeader v write =
      write ("go 1." ++ toString v.toNat ++ " trace" ++ String.ofList [Char.ofNat 0, Char.ofNat 0, Char.ofNat 0]) :=
  rfl

end GoLean.Internal.Trace.Version
