namespace GoLean.Runtime.ScavChunkData

structure Chunk where
  inUse : UInt64
  lastInUse : UInt64
  generation : UInt64
  flags : UInt64

def isEmpty (flags : UInt64) : Bool := flags &&& 1 == 0
def setEmpty (flags : UInt64) : UInt64 := flags &&& ~~~1
def setNonEmpty (flags : UInt64) : UInt64 := flags ||| 1

def pack (d : Chunk) : UInt64 :=
  d.inUse ||| (d.lastInUse <<< (16 : UInt64)) |||
    (d.flags <<< (26 : UInt64)) ||| (d.generation <<< (32 : UInt64))

def unpack (word : UInt64) : Chunk :=
  ⟨word &&& 65535, (word >>> (16 : UInt64)) &&& 1023,
    word >>> (32 : UInt64), (word >>> (26 : UInt64)) &&& 63⟩

def load := unpack
def store := pack

def shouldScavenge (d : Chunk) (current : UInt64) (force : Bool) : Bool :=
  if isEmpty d.flags then false
  else force || (d.inUse < 496 && (d.generation != current || d.lastInUse < 496))

private def advance (d : Chunk) (newGen : UInt64) : Chunk :=
  if d.generation == newGen then d
  else { d with generation := newGen, lastInUse := d.inUse }

def alloc (d : Chunk) (pages newGen : UInt64) : Option Chunk :=
  let next := d.inUse + pages
  if next > 512 then none
  else
    let d := advance d newGen
    some { d with inUse := next, flags := if next == 512 then setEmpty d.flags else d.flags }

def free (d : Chunk) (pages newGen : UInt64) : Option Chunk :=
  if pages > d.inUse then none
  else
    let d := advance d newGen
    some { d with inUse := d.inUse - pages, flags := setNonEmpty d.flags }

theorem isEmpty_low : isEmpty 2 = true := rfl
theorem setEmpty_preserves_other : setEmpty 7 = 6 := rfl
theorem setNonEmpty_preserves_other : setNonEmpty 6 = 7 := rfl
theorem pack_gen : pack ⟨1, 0, 2, 0⟩ = 8589934593 := rfl
theorem unpack_flags : (unpack 4227858432).flags = 63 := rfl
theorem load_eq (w : UInt64) : load w = unpack w := rfl
theorem store_eq (d : Chunk) : store d = pack d := rfl
theorem shouldScavenge_current_dense : shouldScavenge ⟨0, 496, 2, 1⟩ 2 false = false := rfl
theorem alloc_fills : alloc ⟨510, 100, 1, 3⟩ 2 2 = some ⟨512, 510, 2, 2⟩ := rfl
theorem free_zero : free ⟨5, 7, 1, 2⟩ 0 1 = some ⟨5, 7, 1, 3⟩ := rfl

end GoLean.Runtime.ScavChunkData
