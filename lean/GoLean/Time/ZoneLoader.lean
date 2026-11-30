namespace GoLean.Time

-- Go 1.27.0 src/time/zoneinfo_read.go:24–26, 531–571 and
-- src/time/zoneinfo.go:664–698. Outcomes summarize loading and parsing
-- at each source. A successful result identifies the supplied zone.
inductive ZoneAttempt where
  | missing | malformed | ioError | embeddedError | zone (offset : Int)

inductive ZoneDecision where
  | utc | local | invalid | unknown | malformed | ioError | embeddedError | zone (offset : Int)

private def remember (first : Option ZoneDecision) (candidate : ZoneDecision) :
    Option ZoneDecision := first.or (some candidate)

private def finishZoneLoad (first : Option ZoneDecision) : List ZoneAttempt → ZoneDecision
  | [] => first.getD .unknown
  | .missing :: rest => finishZoneLoad first rest
  | .malformed :: rest => finishZoneLoad (remember first .malformed) rest
  | .ioError :: rest => finishZoneLoad (remember first .ioError) rest
  | .embeddedError :: rest => finishZoneLoad (remember first .embeddedError) rest
  | .zone offset :: _ => .zone offset

def registerLoadFromEmbeddedTZData (_previous : Option Nat) (incoming : Option Nat) :
    Option Nat := incoming

def loadLocation (sources : List ZoneAttempt) (embedded root : ZoneAttempt) : ZoneDecision :=
  finishZoneLoad none (sources ++ [embedded, root])

private def isForbidden : List Nat → Bool
  | 46 :: 46 :: _ => true
  | _ :: rest => isForbidden rest
  | [] => false

def loadLocationPublic (name : List Nat) (env : ZoneAttempt) (sources : List ZoneAttempt)
    (embedded root : ZoneAttempt) : ZoneDecision :=
  if name == [] || name == [85, 84, 67] then .utc
  else if name == [76, 111, 99, 97, 108] then .local
  else if name.head? == some 47 || name.head? == some 92 || isForbidden name then .invalid
  else
    match env with
    | .zone offset => .zone offset
    | .ioError =>
        match loadLocation sources embedded root with
        | .zone offset => .zone offset
        | _ => .ioError
    -- The parse-error binding is inner to the source code's err assignment.
    | _ => loadLocation sources embedded root

theorem registerLoadFromEmbeddedTZData_overwrites (old new : Option Nat) :
    registerLoadFromEmbeddedTZData old new = new := rfl

theorem loadLocation_firstSuccess (offset : Int) (rest : List ZoneAttempt) (embedded root : ZoneAttempt) :
    loadLocation (.zone offset :: rest) embedded root = .zone offset := rfl

theorem loadLocation_firstNonMissing :
    loadLocation [.missing, .malformed, .ioError] .embeddedError .missing = .malformed := rfl

theorem loadLocationPublic_empty (env : ZoneAttempt) (sources : List ZoneAttempt)
    (embedded root : ZoneAttempt) : loadLocationPublic [] env sources embedded root = .utc := by
  simp [loadLocationPublic]

theorem loadLocationPublic_badEnvironmentData :
    loadLocationPublic ("GoLeanRegion/UniqueZone".toList.map Char.toNat) .malformed [.ioError] .missing .missing = .ioError := rfl

end GoLean.Time
