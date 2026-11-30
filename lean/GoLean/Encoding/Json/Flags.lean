import Init.Data.BitVec.Basic

namespace GoLean.Encoding.Json

structure Flags where
  presence : BitVec 64
  values : BitVec 64

/-- Go 1.27.0 src/encoding/json/internal/jsonflags/flags.go:22.
    The marker does not observe either argument. -/
def boolsJSONOptions (_ : BitVec 64) : Unit := ()

/-- Go 1.27.0 src/encoding/json/internal/jsonflags/flags.go:176–182. -/
def flagsJoin (dst src : Flags) : Flags :=
  ⟨dst.presence ||| src.presence, (dst.values &&& ~~~src.presence) ||| src.values⟩

/-- Go 1.27.0 src/encoding/json/internal/jsonflags/flags.go:188–199. -/
def flagsSet (state : Flags) (encoded : BitVec 64) : Flags :=
  let id := encoded &&& ~~~(1 : BitVec 64)
  ⟨state.presence ||| id, (state.values &&& ~~~id) ||| (encoded &&& 1) * id⟩

/-- Go 1.27.0 src/encoding/json/internal/jsonflags/flags.go:204–212. -/
def flagsGet (state : Flags) (mask : BitVec 64) : Bool := state.values &&& mask != 0
def flagsHas (state : Flags) (mask : BitVec 64) : Bool := state.presence &&& mask != 0

/-- Go 1.27.0 src/encoding/json/internal/jsonflags/flags.go:216–221. -/
def flagsClear (state : Flags) (mask : BitVec 64) : Flags :=
  ⟨state.presence &&& ~~~mask, state.values &&& ~~~mask⟩

theorem boolsJSONOptions_unit (encoded : BitVec 64) : boolsJSONOptions encoded = () := rfl

theorem flagsJoin_falseOverrides :
    flagsJoin ⟨6, 6⟩ ⟨4, 0⟩ = ⟨6, 2⟩ := rfl

theorem flagsSet_multiple :
    flagsSet ⟨20, 16⟩ 7 = ⟨22, 22⟩ := rfl

theorem flagsGet_any :
    flagsGet ⟨14, 4⟩ 10 = false ∧ flagsGet ⟨14, 4⟩ 12 = true := ⟨rfl, rfl⟩

theorem flagsHas_falsePresent :
    flagsHas ⟨14, 4⟩ 10 = true := rfl

theorem flagsClear_fields :
    flagsClear ⟨14, 12⟩ 4 = ⟨10, 8⟩ := rfl

end GoLean.Encoding.Json
