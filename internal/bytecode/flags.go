package bytecode

// AuxFlags stores independent instruction properties. Bit values are stable.
type AuxFlags uint16

const (
	AuxCommaOk AuxFlags = 1 << iota
	AuxGlobal
	AuxCached
	AuxCondition
	AuxBasicBool
	AuxIsString
	AuxLow
	AuxHigh
	AuxMax
	AuxMakeSliceCheck
	AuxHeap
	AuxBlocking
	AuxIsAddr
	AuxConstant0
	AuxConstant1
)

// AuxFlag converts a runtime property into its wire-description flag.
func AuxFlag(value bool, flag AuxFlags) AuxFlags {
	if value {
		return flag
	}
	return 0
}

func AuxConstantFlags(values [2]bool) AuxFlags {
	return AuxFlag(values[0], AuxConstant0) | AuxFlag(values[1], AuxConstant1)
}

func (a Aux) Constant() [2]bool { return [2]bool{a.Flags&AuxConstant0 != 0, a.Flags&AuxConstant1 != 0} }
func (a *Aux) SetConstant(values [2]bool) {
	a.Flags = a.Flags&^(AuxConstant0|AuxConstant1) | AuxConstantFlags(values)
}

func (a Aux) CommaOk() bool          { return a.Flags&AuxCommaOk != 0 }
func (a *Aux) SetCommaOk(value bool) { a.Flags = a.Flags&^AuxCommaOk | AuxFlag(value, AuxCommaOk) }

func (a Aux) Global() bool          { return a.Flags&AuxGlobal != 0 }
func (a *Aux) SetGlobal(value bool) { a.Flags = a.Flags&^AuxGlobal | AuxFlag(value, AuxGlobal) }

func (a Aux) Cached() bool          { return a.Flags&AuxCached != 0 }
func (a *Aux) SetCached(value bool) { a.Flags = a.Flags&^AuxCached | AuxFlag(value, AuxCached) }

func (a Aux) Condition() bool { return a.Flags&AuxCondition != 0 }
func (a *Aux) SetCondition(value bool) {
	a.Flags = a.Flags&^AuxCondition | AuxFlag(value, AuxCondition)
}

func (a Aux) BasicBool() bool { return a.Flags&AuxBasicBool != 0 }
func (a *Aux) SetBasicBool(value bool) {
	a.Flags = a.Flags&^AuxBasicBool | AuxFlag(value, AuxBasicBool)
}

func (a Aux) IsString() bool          { return a.Flags&AuxIsString != 0 }
func (a *Aux) SetIsString(value bool) { a.Flags = a.Flags&^AuxIsString | AuxFlag(value, AuxIsString) }

func (a Aux) Low() bool          { return a.Flags&AuxLow != 0 }
func (a *Aux) SetLow(value bool) { a.Flags = a.Flags&^AuxLow | AuxFlag(value, AuxLow) }

func (a Aux) High() bool          { return a.Flags&AuxHigh != 0 }
func (a *Aux) SetHigh(value bool) { a.Flags = a.Flags&^AuxHigh | AuxFlag(value, AuxHigh) }

func (a Aux) Max() bool          { return a.Flags&AuxMax != 0 }
func (a *Aux) SetMax(value bool) { a.Flags = a.Flags&^AuxMax | AuxFlag(value, AuxMax) }

func (a Aux) MakeSliceCheck() bool { return a.Flags&AuxMakeSliceCheck != 0 }
func (a *Aux) SetMakeSliceCheck(value bool) {
	a.Flags = a.Flags&^AuxMakeSliceCheck | AuxFlag(value, AuxMakeSliceCheck)
}

func (a Aux) Heap() bool          { return a.Flags&AuxHeap != 0 }
func (a *Aux) SetHeap(value bool) { a.Flags = a.Flags&^AuxHeap | AuxFlag(value, AuxHeap) }

func (a Aux) Blocking() bool          { return a.Flags&AuxBlocking != 0 }
func (a *Aux) SetBlocking(value bool) { a.Flags = a.Flags&^AuxBlocking | AuxFlag(value, AuxBlocking) }

func (a Aux) IsAddr() bool          { return a.Flags&AuxIsAddr != 0 }
func (a *Aux) SetIsAddr(value bool) { a.Flags = a.Flags&^AuxIsAddr | AuxFlag(value, AuxIsAddr) }
