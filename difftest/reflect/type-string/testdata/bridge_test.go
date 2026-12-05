package reflect

import "internal/abi"

func GoLeanRtypeString(t Type) (raw string, extraStar bool, text string) {
	r := t.(*rtype)
	return r.nameOff(r.t.Str).Name(), r.t.TFlag&abi.TFlagExtraStar != 0, r.String()
}
