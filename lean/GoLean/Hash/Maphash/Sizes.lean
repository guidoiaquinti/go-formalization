namespace GoLean.Hash.Maphash.Sizes

-- Go 1.27.0, src/hash/maphash/maphash.go:108–120, 284–288.
-- The write buffer is a fixed array. Go's constant len expression does
-- not evaluate its receiver, even when the pointer is nil.
abbrev Buffer := Vector UInt8 128

def size (_ : Option Buffer) : Nat := 8

def blockSize (_ : Option Buffer) : Nat := (Vector.replicate 128 (0 : UInt8)).size

theorem size_spec (buffer : Option Buffer) : size buffer = 8 := rfl

theorem blockSize_spec (buffer : Option Buffer) : blockSize buffer = 128 := rfl

end GoLean.Hash.Maphash.Sizes
