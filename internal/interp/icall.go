package interp

// IcallContext owns the reflection method slots allocated by a backend.
type IcallContext interface {
	IcallAlloc() int
	ResetContext()
}

// SetIcallContext attaches the slot owner before publishing the interpreter.
func (i *Interp) SetIcallContext(ctx IcallContext) { i.icall = ctx }

// IcallAlloc returns the number of reflection method slots owned by i.
func (i *Interp) IcallAlloc() int {
	if i.icall != nil {
		return i.icall.IcallAlloc()
	}
	return 0
}

// ResetIcall invalidates i's reflected methods. The interpreter and any values
// it produced must no longer be in use.
func (i *Interp) ResetIcall() {
	if i.icall != nil {
		i.icall.ResetContext()
	}
}

// UnsafeRelease releases i's reflection method slots.
func (i *Interp) UnsafeRelease() { i.ResetIcall() }
