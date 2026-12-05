namespace GoLean.Hash.Fnv.Sizes

def size32 (_ : Option (BitVec 32)) : Nat := 4

theorem size32_spec (state : Option (BitVec 32)) :
    size32 state = 4 := rfl

def blockSize32 (_ : Option (BitVec 32)) : Nat := 1

theorem blockSize32_spec (state : Option (BitVec 32)) :
    blockSize32 state = 1 := rfl

def size32a (_ : Option (BitVec 32)) : Nat := 4

theorem size32a_spec (state : Option (BitVec 32)) :
    size32a state = 4 := rfl

def blockSize32a (_ : Option (BitVec 32)) : Nat := 1

theorem blockSize32a_spec (state : Option (BitVec 32)) :
    blockSize32a state = 1 := rfl

def size64 (_ : Option (BitVec 64)) : Nat := 8

theorem size64_spec (state : Option (BitVec 64)) :
    size64 state = 8 := rfl

def blockSize64 (_ : Option (BitVec 64)) : Nat := 1

theorem blockSize64_spec (state : Option (BitVec 64)) :
    blockSize64 state = 1 := rfl

def size64a (_ : Option (BitVec 64)) : Nat := 8

theorem size64a_spec (state : Option (BitVec 64)) :
    size64a state = 8 := rfl

def blockSize64a (_ : Option (BitVec 64)) : Nat := 1

theorem blockSize64a_spec (state : Option (BitVec 64)) :
    blockSize64a state = 1 := rfl

def size128 (_ : Option (BitVec 128)) : Nat := 16

theorem size128_spec (state : Option (BitVec 128)) :
    size128 state = 16 := rfl

def blockSize128 (_ : Option (BitVec 128)) : Nat := 1

theorem blockSize128_spec (state : Option (BitVec 128)) :
    blockSize128 state = 1 := rfl

def size128a (_ : Option (BitVec 128)) : Nat := 16

theorem size128a_spec (state : Option (BitVec 128)) :
    size128a state = 16 := rfl

def blockSize128a (_ : Option (BitVec 128)) : Nat := 1

theorem blockSize128a_spec (state : Option (BitVec 128)) :
    blockSize128a state = 1 := rfl

end GoLean.Hash.Fnv.Sizes
