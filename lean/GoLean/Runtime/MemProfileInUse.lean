import Init.Data.SInt.Lemmas

namespace GoLean.Runtime.MemProfileInUse

/-- Go 1.27.0 runtime/mprof.go:879–892. Each counter and result is a
signed 64-bit word on every target. The unchanged stack slots are omitted. -/
structure Counters where
  allocBytes : Int64
  freeBytes : Int64
  allocObjects : Int64
  freeObjects : Int64

def inUseBytes (record : Counters) : Int64 :=
  record.allocBytes - record.freeBytes

def inUseObjects (record : Counters) : Int64 :=
  record.allocObjects - record.freeObjects

theorem inUseBytes_signed (record : Counters) :
    (inUseBytes record).toInt =
      (record.allocBytes.toInt - record.freeBytes.toInt).bmod (2 ^ 64) :=
  Int64.toInt_sub _ _

theorem inUseObjects_signed (record : Counters) :
    (inUseObjects record).toInt =
      (record.allocObjects.toInt - record.freeObjects.toInt).bmod (2 ^ 64) :=
  Int64.toInt_sub _ _

end GoLean.Runtime.MemProfileInUse
