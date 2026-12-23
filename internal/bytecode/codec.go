package bytecode

import (
	"encoding/binary"
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"go/token"
	"reflect"
	"sort"
)

// The payload is schema-specific: fields use declaration-order bitmap bits,
// integers use unsigned/zigzag varints, and containers use length+1 (zero is nil).
// Unknown bits, noncanonical varints, duplicate map keys and trailing bytes fail.
// Keep the typed routines below in sync with the wire structs.
const (
	bytecodeCodecDepth        = 128
	bytecodeCodecNodes        = 4 << 20
	bytecodeCodecBudget       = 256 << 20
	bytecodeAuxBudget         = 872
	bytecodeInstructionBudget = 176
)

type bytecodeDataEncoder struct {
	data         []byte
	err          error
	depth, nodes int
	budget       uint64
}
type bytecodeDataDecoder struct {
	PackedBinary     []PackedBinary
	PackedUnary      []PackedUnary
	PackedPhi        []PackedPhi
	PackedJump       []PackedJump
	PackedIf         []PackedIf
	PackedReturn     []PackedReturn
	PackedExtract    []PackedExtract
	PackedNext       []PackedNext
	PackedField      []PackedField
	PackedLookup     []PackedLookup
	PackedIndex      []PackedIndex
	PackedSlice      []PackedSlice
	PackedRange      []PackedRange
	PackedAssert     []PackedAssert
	PackedConversion []PackedConversion
	PackedCreation   []PackedCreation
	PackedSend       []PackedSend
	PackedStore      []PackedStore
	PackedMap        []PackedMap
	PackedPanic      []PackedPanic
	PackedClosure    []PackedClosure
	PackedCall       []PackedCall
	PackedSelect     []PackedSelect
	PackedDebug      []PackedDebug

	data         []byte
	off          int
	err          error
	depth, nodes int
	budget       uint64
}

func Encode(p *Program) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("ixgo bytecode codec: nil program")
	}
	e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
	codecbytecodeProgramEncode(&e, p)
	if e.err != nil {
		return nil, e.err
	}
	return e.data, nil
}
func Decode(data []byte) (Program, error) {
	var p Program
	if len(data) > MaxSize {
		return p, fmt.Errorf("ixgo bytecode codec: payload exceeds limit")
	}
	d := bytecodeDataDecoder{data: data, budget: bytecodeCodecBudget}
	codecbytecodeProgramDecode(&d, &p)
	if d.err == nil && d.off != len(data) {
		d.fail("trailing payload")
	}
	if d.err != nil {
		return Program{}, d.err
	}
	return p, nil
}
func (e *bytecodeDataEncoder) fail(s string) {
	if e.err == nil {
		e.err = fmt.Errorf("ixgo bytecode codec: %s", s)
	}
}
func (d *bytecodeDataDecoder) fail(s string) {
	if d.err == nil {
		d.err = fmt.Errorf("ixgo bytecode codec: %s", s)
	}
}
func (e *bytecodeDataEncoder) enter() bool {
	if e.err != nil {
		return false
	}
	e.nodes++
	if e.depth >= bytecodeCodecDepth || e.nodes > bytecodeCodecNodes {
		e.fail("resource limit")
		return false
	}
	e.depth++
	return true
}
func (d *bytecodeDataDecoder) enter() bool {
	if d.err != nil {
		return false
	}
	d.nodes++
	if d.depth >= bytecodeCodecDepth || d.nodes > bytecodeCodecNodes {
		d.fail("resource limit")
		return false
	}
	d.depth++
	return true
}
func (e *bytecodeDataEncoder) charge(n, size uint64) bool {
	if e.err != nil {
		return false
	}
	if size == 0 {
		size = 1
	}
	if n > bytecodeCodecNodes || n > e.budget/size {
		e.fail("allocation limit")
		return false
	}
	e.budget -= n * size
	return true
}
func (d *bytecodeDataDecoder) charge(n, size uint64) bool {
	if d.err != nil {
		return false
	}
	if size == 0 {
		size = 1
	}
	if n > bytecodeCodecNodes || n > d.budget/size {
		d.fail("allocation limit")
		return false
	}
	d.budget -= n * size
	return true
}
func (e *bytecodeDataEncoder) u(v uint64) {
	if e.err != nil {
		return
	}
	var b [10]byte
	n := binary.PutUvarint(b[:], v)
	if len(e.data) > MaxSize-n {
		e.fail("payload exceeds limit")
		return
	}
	e.data = append(e.data, b[:n]...)
}
func (d *bytecodeDataDecoder) u() uint64 {
	if d.err != nil {
		return 0
	}
	v, n := binary.Uvarint(d.data[d.off:])
	if n <= 0 {
		d.fail("invalid or truncated varint")
		return 0
	}
	if n > 1 && d.data[d.off+n-1] == 0 {
		d.fail("noncanonical varint")
		return 0
	}
	d.off += n
	return v
}
func (e *bytecodeDataEncoder) text(v string) {
	if e.err != nil {
		return
	}
	if len(v) > MaxSize || uint64(len(v)) > e.budget {
		e.fail("string limit")
		return
	}
	e.budget -= uint64(len(v))
	e.u(uint64(len(v)))
	if e.err != nil {
		return
	}
	if len(v) > MaxSize-len(e.data) {
		e.fail("payload exceeds limit")
		return
	}
	e.data = append(e.data, v...)
}
func (d *bytecodeDataDecoder) text() string {
	n := d.u()
	if d.err != nil {
		return ""
	}
	if n > uint64(len(d.data)-d.off) || n > d.budget {
		d.fail("invalid string length")
		return ""
	}
	d.budget -= n
	s := string(d.data[d.off : d.off+int(n)])
	d.off += int(n)
	return s
}

func codecbytecodeProgramZero(v *Program) bool {
	return v.RuntimeTypeNames == nil && v.FileSet == nil && v.Externals == nil && v.Members == nil && v.Version == 0 && v.GoVersion == "" && v.GOOS == "" && v.GOARCH == "" && v.Compiler == "" && v.Mode == 0 && v.Main == "" && v.Packages == nil && codecbytecodeTypeTableZero(&v.Types) && v.Functions == nil && v.Globals == nil && v.Methods == nil && v.GC == false
}

func codecbytecodeProgramEncode(e *bytecodeDataEncoder, v *Program) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.RuntimeTypeNames == nil) {
		m0 |= uint64(1) << 0
	}
	if !(v.FileSet == nil) {
		m0 |= uint64(1) << 1
	}
	if !(v.Externals == nil) {
		m0 |= uint64(1) << 2
	}
	if !(v.Members == nil) {
		m0 |= uint64(1) << 3
	}
	if !(v.Version == 0) {
		m0 |= uint64(1) << 4
	}
	if !(v.GoVersion == "") {
		m0 |= uint64(1) << 5
	}
	if !(v.GOOS == "") {
		m0 |= uint64(1) << 6
	}
	if !(v.GOARCH == "") {
		m0 |= uint64(1) << 7
	}
	if !(v.Compiler == "") {
		m0 |= uint64(1) << 8
	}
	if !(v.Mode == 0) {
		m0 |= uint64(1) << 9
	}
	if !(v.Main == "") {
		m0 |= uint64(1) << 10
	}
	if !(v.Packages == nil) {
		m0 |= uint64(1) << 11
	}
	if !(codecbytecodeTypeTableZero(&v.Types)) {
		m0 |= uint64(1) << 12
	}
	if !(v.Functions == nil) {
		m0 |= uint64(1) << 13
	}
	if !(v.Globals == nil) {
		m0 |= uint64(1) << 14
	}
	if !(v.Methods == nil) {
		m0 |= uint64(1) << 15
	}
	if !(v.GC == false) {
		m0 |= uint64(1) << 16
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codec__bytecodeRuntimeNameEncode(e, &v.RuntimeTypeNames)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecBytesEncode(e, &v.FileSet)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__bytecodeExternalEncode(e, &v.Externals)
	}
	if m0&(uint64(1)<<3) != 0 {
		codec__bytecodeMemberEncode(e, &v.Members)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecintEncode(e, &v.Version)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecstringEncode(e, &v.GoVersion)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecstringEncode(e, &v.GOOS)
	}
	if m0&(uint64(1)<<7) != 0 {
		codecstringEncode(e, &v.GOARCH)
	}
	if m0&(uint64(1)<<8) != 0 {
		codecstringEncode(e, &v.Compiler)
	}
	if m0&(uint64(1)<<9) != 0 {
		codecModeEncode(e, &v.Mode)
	}
	if m0&(uint64(1)<<10) != 0 {
		codecstringEncode(e, &v.Main)
	}
	if m0&(uint64(1)<<11) != 0 {
		codec__bytecodePackageEncode(e, &v.Packages)
	}
	if m0&(uint64(1)<<12) != 0 {
		codecbytecodeTypeTableEncode(e, &v.Types)
	}
	if m0&(uint64(1)<<13) != 0 {
		codec__bytecodeFunctionEncode(e, &v.Functions)
	}
	if m0&(uint64(1)<<14) != 0 {
		codec__bytecodeGlobalEncode(e, &v.Globals)
	}
	if m0&(uint64(1)<<15) != 0 {
		codec__bytecodeMethodEncode(e, &v.Methods)
	}
}

func codecbytecodeProgramDecode(d *bytecodeDataDecoder, v *Program) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>17 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codec__bytecodeRuntimeNameDecode(d, &v.RuntimeTypeNames)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecBytesDecode(d, &v.FileSet)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__bytecodeExternalDecode(d, &v.Externals)
	}
	if m0&(uint64(1)<<3) != 0 {
		codec__bytecodeMemberDecode(d, &v.Members)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecintDecode(d, &v.Version)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecstringDecode(d, &v.GoVersion)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecstringDecode(d, &v.GOOS)
	}
	if m0&(uint64(1)<<7) != 0 {
		codecstringDecode(d, &v.GOARCH)
	}
	if m0&(uint64(1)<<8) != 0 {
		codecstringDecode(d, &v.Compiler)
	}
	if m0&(uint64(1)<<9) != 0 {
		codecModeDecode(d, &v.Mode)
	}
	if m0&(uint64(1)<<10) != 0 {
		codecstringDecode(d, &v.Main)
	}
	if m0&(uint64(1)<<11) != 0 {
		codec__bytecodePackageDecode(d, &v.Packages)
	}
	if m0&(uint64(1)<<12) != 0 {
		codecbytecodeTypeTableDecode(d, &v.Types)
	}
	if m0&(uint64(1)<<13) != 0 {
		codec__bytecodeFunctionDecode(d, &v.Functions)
	}
	if m0&(uint64(1)<<14) != 0 {
		codec__bytecodeGlobalDecode(d, &v.Globals)
	}
	if m0&(uint64(1)<<15) != 0 {
		codec__bytecodeMethodDecode(d, &v.Methods)
	}
	if m0&(uint64(1)<<16) != 0 {
		v.GC = true
	}
}

func codec__bytecodeRuntimeNameEncode(e *bytecodeDataEncoder, v *[]RuntimeName) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 40) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeRuntimeNameEncode(e, &(*v)[i])
	}
}

func codec__bytecodeRuntimeNameDecode(d *bytecodeDataDecoder, v *[]RuntimeName) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 40) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]RuntimeName, int(n))
	for i := range *v {
		codecbytecodeRuntimeNameDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeRuntimeNameZero(v *RuntimeName) bool {
	return v.Type == 0 && v.Name == "" && v.Package == ""
}

func codecbytecodeRuntimeNameEncode(e *bytecodeDataEncoder, v *RuntimeName) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Type == 0) {
		m0 |= uint64(1) << 0
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Package == "") {
		m0 |= uint64(1) << 2
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringEncode(e, &v.Package)
	}
}

func codecbytecodeRuntimeNameDecode(d *bytecodeDataDecoder, v *RuntimeName) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>3 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringDecode(d, &v.Package)
	}
}

func codecbytecodeTypeIDEncode(e *bytecodeDataEncoder, v *TypeID) {
	e.u(uint64(*v))
}

func codecbytecodeTypeIDDecode(d *bytecodeDataDecoder, v *TypeID) {
	n := d.u()
	x := TypeID(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codecstringEncode(e *bytecodeDataEncoder, v *string) {
	e.text(string(*v))
}

func codecstringDecode(d *bytecodeDataDecoder, v *string) {
	*v = string(d.text())
}

func codecBytesEncode(e *bytecodeDataEncoder, v *[]byte) {
	if *v == nil {
		e.u(0)
		return
	}
	if len(*v) > MaxSize || uint64(len(*v)) > e.budget {
		e.fail("byte slice limit")
		return
	}
	e.budget -= uint64(len(*v))
	e.u(uint64(len(*v)) + 1)
	if e.err != nil {
		return
	}
	if len(*v) > MaxSize-len(e.data) {
		e.fail("payload exceeds limit")
		return
	}
	e.data = append(e.data, (*v)...)
}

func codecBytesDecode(d *bytecodeDataDecoder, v *[]byte) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || n > d.budget {
		d.fail("invalid byte slice length")
		return
	}
	d.budget -= n
	*v = make([]byte, int(n))
	copy(*v, d.data[d.off:d.off+int(n)])
	d.off += int(n)
}

func codecbyteEncode(e *bytecodeDataEncoder, v *byte) {
	e.u(uint64(*v))
}

func codecbyteDecode(d *bytecodeDataDecoder, v *byte) {
	n := d.u()
	x := byte(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codec__bytecodeExternalEncode(e *bytecodeDataEncoder, v *[]External) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 80) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeExternalEncode(e, &(*v)[i])
	}
}

func codec__bytecodeExternalDecode(d *bytecodeDataDecoder, v *[]External) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 80) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]External, int(n))
	for i := range *v {
		codecbytecodeExternalDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeExternalZero(v *External) bool {
	return v.Symbol == "" && v.Package == "" && v.Name == "" && v.Receiver == 0 && v.Signature == 0 && !v.Link
}

func codecbytecodeExternalEncode(e *bytecodeDataEncoder, v *External) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Symbol == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Package == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 2
	}
	if !(v.Receiver == 0) {
		m0 |= uint64(1) << 3
	}
	if !(v.Signature == 0) {
		m0 |= uint64(1) << 4
	}
	if v.Link {
		m0 |= uint64(1) << 5
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Symbol)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Package)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Receiver)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Signature)
	}
}

func codecbytecodeExternalDecode(d *bytecodeDataDecoder, v *External) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>6 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Symbol)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Package)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Receiver)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Signature)
	}
	if m0&(uint64(1)<<5) != 0 {
		v.Link = true
	}
}

func codec__bytecodeMemberEncode(e *bytecodeDataEncoder, v *[]Member) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 64) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeMemberEncode(e, &(*v)[i])
	}
}

func codec__bytecodeMemberDecode(d *bytecodeDataDecoder, v *[]Member) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 64) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]Member, int(n))
	for i := range *v {
		codecbytecodeMemberDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeMemberZero(v *Member) bool {
	return v.Package == "" && v.Name == "" && v.Kind == MemberInvalid && v.Type == 0 && v.Value == ""
}

func codecbytecodeMemberEncode(e *bytecodeDataEncoder, v *Member) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Package == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Kind == MemberInvalid) {
		m0 |= uint64(1) << 2
	}
	if !(v.Type == 0) {
		m0 |= uint64(1) << 3
	}
	if !(v.Value == "") {
		m0 |= uint64(1) << 4
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Package)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecuint8Encode(e, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringEncode(e, &v.Value)
	}
}

func codecbytecodeMemberDecode(d *bytecodeDataDecoder, v *Member) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>5 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Package)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecuint8Decode(d, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringDecode(d, &v.Value)
	}
}

func codecintEncode(e *bytecodeDataEncoder, v *int) {
	x := int64(*v)
	e.u(uint64(x<<1) ^ uint64(x>>63))
}

func codecintDecode(d *bytecodeDataDecoder, v *int) {
	n := d.u()
	x := int64(n>>1) ^ -int64(n&1)
	y := int(x)
	if int64(y) != x {
		d.fail("integer overflow")
		return
	}
	*v = y
}

func codecModeEncode(e *bytecodeDataEncoder, v *Mode) {
	e.u(uint64(*v))
}

func codecModeDecode(d *bytecodeDataDecoder, v *Mode) {
	n := d.u()
	x := Mode(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codec__bytecodePackageEncode(e *bytecodeDataEncoder, v *[]Package) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 40) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodePackageEncode(e, &(*v)[i])
	}
}

func codec__bytecodePackageDecode(d *bytecodeDataDecoder, v *[]Package) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 40) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]Package, int(n))
	for i := range *v {
		codecbytecodePackageDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodePackageZero(v *Package) bool {
	return v.Path == "" && v.Name == "" && v.Host == false
}

func codecbytecodePackageEncode(e *bytecodeDataEncoder, v *Package) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Path == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Host == false) {
		m0 |= uint64(1) << 2
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Path)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Name)
	}
}

func codecbytecodePackageDecode(d *bytecodeDataDecoder, v *Package) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>3 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Path)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		v.Host = true
	}
}

func codecboolEncode(e *bytecodeDataEncoder, v *bool) {
	if *v {
		e.u(1)
	} else {
		e.u(0)
	}
}

func codecboolDecode(d *bytecodeDataDecoder, v *bool) {
	n := d.u()
	if n > 1 {
		d.fail("invalid bool")
		return
	}
	*v = n == 1
}

func codecbytecodeTypeTableZero(v *TypeTable) bool {
	return v.Types == nil && v.Packages == nil
}

func codecbytecodeTypeTableEncode(e *bytecodeDataEncoder, v *TypeTable) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Types == nil) {
		m0 |= uint64(1) << 0
	}
	if !(v.Packages == nil) {
		m0 |= uint64(1) << 1
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codec__bytecodeTypeNodeEncode(e, &v.Types)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__bytecodeTypePackageEncode(e, &v.Packages)
	}
}

func codecbytecodeTypeTableDecode(d *bytecodeDataDecoder, v *TypeTable) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>2 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codec__bytecodeTypeNodeDecode(d, &v.Types)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__bytecodeTypePackageDecode(d, &v.Packages)
	}
}

func codec__bytecodeTypeNodeEncode(e *bytecodeDataEncoder, v *[]TypeNode) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 240) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeTypeNodeEncode(e, &(*v)[i])
	}
}

func codec__bytecodeTypeNodeDecode(d *bytecodeDataDecoder, v *[]TypeNode) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 240) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]TypeNode, int(n))
	for i := range *v {
		codecbytecodeTypeNodeDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTypeNodeZero(v *TypeNode) bool {
	return v.Kind == TypeInvalid && v.Name == "" && v.Package == "" && v.Scope == 0 && v.Basic == 0 && v.Len == 0 && v.Dir == 0 && v.Elem == 0 && v.Key == 0 && v.Underlying == 0 && v.Fields == nil && v.Params == nil && v.Results == nil && v.Receiver == 0 && v.Variadic == false && v.Methods == nil && v.Embeddeds == nil && v.Implicit == false
}

func codecbytecodeTypeNodeEncode(e *bytecodeDataEncoder, v *TypeNode) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == TypeInvalid) {
		m0 |= uint64(1) << 0
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Package == "") {
		m0 |= uint64(1) << 2
	}
	if !(v.Scope == 0) {
		m0 |= uint64(1) << 3
	}
	if !(v.Basic == 0) {
		m0 |= uint64(1) << 4
	}
	if !(v.Len == 0) {
		m0 |= uint64(1) << 5
	}
	if !(v.Dir == 0) {
		m0 |= uint64(1) << 6
	}
	if !(v.Elem == 0) {
		m0 |= uint64(1) << 7
	}
	if !(v.Key == 0) {
		m0 |= uint64(1) << 8
	}
	if !(v.Underlying == 0) {
		m0 |= uint64(1) << 9
	}
	if !(v.Fields == nil) {
		m0 |= uint64(1) << 10
	}
	if !(v.Params == nil) {
		m0 |= uint64(1) << 11
	}
	if !(v.Results == nil) {
		m0 |= uint64(1) << 12
	}
	if !(v.Receiver == 0) {
		m0 |= uint64(1) << 13
	}
	if !(v.Variadic == false) {
		m0 |= uint64(1) << 14
	}
	if !(v.Methods == nil) {
		m0 |= uint64(1) << 15
	}
	if !(v.Embeddeds == nil) {
		m0 |= uint64(1) << 16
	}
	if !(v.Implicit == false) {
		m0 |= uint64(1) << 17
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Encode(e, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringEncode(e, &v.Package)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Scope)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecintEncode(e, &v.Basic)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecint64Encode(e, &v.Len)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecintEncode(e, &v.Dir)
	}
	if m0&(uint64(1)<<7) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Elem)
	}
	if m0&(uint64(1)<<8) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Key)
	}
	if m0&(uint64(1)<<9) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Underlying)
	}
	if m0&(uint64(1)<<10) != 0 {
		codec__bytecodeTypeVarEncode(e, &v.Fields)
	}
	if m0&(uint64(1)<<11) != 0 {
		codec__bytecodeTypeVarEncode(e, &v.Params)
	}
	if m0&(uint64(1)<<12) != 0 {
		codec__bytecodeTypeVarEncode(e, &v.Results)
	}
	if m0&(uint64(1)<<13) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Receiver)
	}
	if m0&(uint64(1)<<15) != 0 {
		codec__bytecodeTypeMethodEncode(e, &v.Methods)
	}
	if m0&(uint64(1)<<16) != 0 {
		codec__bytecodeTypeIDEncode(e, &v.Embeddeds)
	}
}

func codecbytecodeTypeNodeDecode(d *bytecodeDataDecoder, v *TypeNode) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>18 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Decode(d, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringDecode(d, &v.Package)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Scope)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecintDecode(d, &v.Basic)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecint64Decode(d, &v.Len)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecintDecode(d, &v.Dir)
	}
	if m0&(uint64(1)<<7) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Elem)
	}
	if m0&(uint64(1)<<8) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Key)
	}
	if m0&(uint64(1)<<9) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Underlying)
	}
	if m0&(uint64(1)<<10) != 0 {
		codec__bytecodeTypeVarDecode(d, &v.Fields)
	}
	if m0&(uint64(1)<<11) != 0 {
		codec__bytecodeTypeVarDecode(d, &v.Params)
	}
	if m0&(uint64(1)<<12) != 0 {
		codec__bytecodeTypeVarDecode(d, &v.Results)
	}
	if m0&(uint64(1)<<13) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Receiver)
	}
	if m0&(uint64(1)<<14) != 0 {
		v.Variadic = true
	}
	if m0&(uint64(1)<<15) != 0 {
		codec__bytecodeTypeMethodDecode(d, &v.Methods)
	}
	if m0&(uint64(1)<<16) != 0 {
		codec__bytecodeTypeIDDecode(d, &v.Embeddeds)
	}
	if m0&(uint64(1)<<17) != 0 {
		v.Implicit = true
	}
}

func codecint64Encode(e *bytecodeDataEncoder, v *int64) {
	x := int64(*v)
	e.u(uint64(x<<1) ^ uint64(x>>63))
}

func codecint64Decode(d *bytecodeDataDecoder, v *int64) {
	n := d.u()
	x := int64(n>>1) ^ -int64(n&1)
	y := int64(x)
	if int64(y) != x {
		d.fail("integer overflow")
		return
	}
	*v = y
}

func codec__bytecodeTypeVarEncode(e *bytecodeDataEncoder, v *[]TypeVar) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 64) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeTypeVarEncode(e, &(*v)[i])
	}
}

func codec__bytecodeTypeVarDecode(d *bytecodeDataDecoder, v *[]TypeVar) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 64) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]TypeVar, int(n))
	for i := range *v {
		codecbytecodeTypeVarDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTypeVarZero(v *TypeVar) bool {
	return v.Name == "" && v.Package == "" && v.Type == 0 && v.Embedded == false && v.Tag == ""
}

func codecbytecodeTypeVarEncode(e *bytecodeDataEncoder, v *TypeVar) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Name == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Package == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Type == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.Embedded == false) {
		m0 |= uint64(1) << 3
	}
	if !(v.Tag == "") {
		m0 |= uint64(1) << 4
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Package)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringEncode(e, &v.Tag)
	}
}

func codecbytecodeTypeVarDecode(d *bytecodeDataDecoder, v *TypeVar) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>5 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Package)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
	if m0&(uint64(1)<<3) != 0 {
		v.Embedded = true
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringDecode(d, &v.Tag)
	}
}

func codec_bytecodeTypeVarEncode(e *bytecodeDataEncoder, v **TypeVar) {
	if *v == nil {
		e.u(0)
		return
	}
	e.u(1)
	if !e.charge(1, 64) {
		return
	}
	codecbytecodeTypeVarEncode(e, *v)
}

func codec_bytecodeTypeVarDecode(d *bytecodeDataDecoder, v **TypeVar) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	if n != 1 {
		d.fail("invalid pointer")
		return
	}
	if !d.charge(1, 64) {
		return
	}
	*v = new(TypeVar)
	codecbytecodeTypeVarDecode(d, *v)
}

func codec__bytecodeTypeMethodEncode(e *bytecodeDataEncoder, v *[]TypeMethod) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 40) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeTypeMethodEncode(e, &(*v)[i])
	}
}

func codec__bytecodeTypeMethodDecode(d *bytecodeDataDecoder, v *[]TypeMethod) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 40) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]TypeMethod, int(n))
	for i := range *v {
		codecbytecodeTypeMethodDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTypeMethodZero(v *TypeMethod) bool {
	return v.Name == "" && v.Package == "" && v.Receiver == 0 && v.Signature == 0
}

func codecbytecodeTypeMethodEncode(e *bytecodeDataEncoder, v *TypeMethod) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Name == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Package == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Receiver == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.Signature == 0) {
		m0 |= uint64(1) << 3
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Package)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Receiver)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Signature)
	}
}

func codecbytecodeTypeMethodDecode(d *bytecodeDataDecoder, v *TypeMethod) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>4 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Package)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Receiver)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Signature)
	}
}

func codec__bytecodeTypeIDEncode(e *bytecodeDataEncoder, v *[]TypeID) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 8) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeTypeIDEncode(e, &(*v)[i])
	}
}

func codec__bytecodeTypeIDDecode(d *bytecodeDataDecoder, v *[]TypeID) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]TypeID, int(n))
	for i := range *v {
		codecbytecodeTypeIDDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codec__bytecodeTypePackageEncode(e *bytecodeDataEncoder, v *[]TypePackage) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 32) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeTypePackageEncode(e, &(*v)[i])
	}
}

func codec__bytecodeTypePackageDecode(d *bytecodeDataDecoder, v *[]TypePackage) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 32) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]TypePackage, int(n))
	for i := range *v {
		codecbytecodeTypePackageDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTypePackageZero(v *TypePackage) bool { return v.Path == "" && v.Name == "" }

func codecbytecodeTypePackageEncode(e *bytecodeDataEncoder, v *TypePackage) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Path == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 1
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Path)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Name)
	}
}

func codecbytecodeTypePackageDecode(d *bytecodeDataDecoder, v *TypePackage) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>2 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Path)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Name)
	}
}

func codec__bytecodeFunctionEncode(e *bytecodeDataEncoder, v *[]Function) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 536) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeFunctionEncode(e, &(*v)[i])
	}
}

func codec__bytecodeFunctionDecode(d *bytecodeDataDecoder, v *[]Function) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 536) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]Function, int(n))
	for i := range *v {
		codecbytecodeFunctionDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeFunctionZero(v *Function) bool {
	return v.Memo == nil && v.InjectReturns == nil && v.NamedResults == nil && v.Name == "" && v.Package == "" && v.Member == "" && v.Signature == 0 && v.Args == 0 && v.Results == 0 && v.Env == 0 && v.Stack == nil && v.Blocks == nil && v.Code == nil && v.Recover == false && v.RecoverPC == 0 && v.CacheRegs == nil && v.ClearRanges == nil && v.LocalRefs == nil && v.ChildFrame == 0 && v.HasGC == false && v.GCRegs == nil && v.NameMetadata == "" && codectoken_PositionZero(&v.Entry) && v.Positions == nil && v.InterfaceThunk == false && v.Numeric == nil && v.GCPlan == nil && v.CallRoots == nil && v.EntryPos == token.NoPos && v.Trace == nil
}

func codecbytecodeFunctionEncode(e *bytecodeDataEncoder, v *Function) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Memo == nil) {
		m0 |= uint64(1) << 0
	}
	if !(v.InjectReturns == nil) {
		m0 |= uint64(1) << 1
	}
	if !(v.NamedResults == nil) {
		m0 |= uint64(1) << 2
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 3
	}
	if !(v.Package == "") {
		m0 |= uint64(1) << 4
	}
	if !(v.Member == "") {
		m0 |= uint64(1) << 5
	}
	if !(v.Signature == 0) {
		m0 |= uint64(1) << 6
	}
	if !(v.Args == 0) {
		m0 |= uint64(1) << 7
	}
	if !(v.Results == 0) {
		m0 |= uint64(1) << 8
	}
	if !(v.Env == 0) {
		m0 |= uint64(1) << 9
	}
	if !(v.Stack == nil) {
		m0 |= uint64(1) << 10
	}
	if !(v.Blocks == nil) {
		m0 |= uint64(1) << 11
	}
	if !(v.Code == nil) {
		m0 |= uint64(1) << 12
	}
	if !(v.Recover == false) {
		m0 |= uint64(1) << 13
	}
	if !(v.RecoverPC == 0) {
		m0 |= uint64(1) << 14
	}
	if !(v.CacheRegs == nil) {
		m0 |= uint64(1) << 15
	}
	if !(v.ClearRanges == nil) {
		m0 |= uint64(1) << 16
	}
	if !(v.LocalRefs == nil) {
		m0 |= uint64(1) << 17
	}
	if !(v.ChildFrame == 0) {
		m0 |= uint64(1) << 18
	}
	if !(v.HasGC == false) {
		m0 |= uint64(1) << 19
	}
	if !(v.GCRegs == nil) {
		m0 |= uint64(1) << 20
	}
	if !(v.NameMetadata == "") {
		m0 |= uint64(1) << 21
	}
	if !(codectoken_PositionZero(&v.Entry)) {
		m0 |= uint64(1) << 22
	}
	if !(v.Positions == nil) {
		m0 |= uint64(1) << 23
	}
	if !(v.InterfaceThunk == false) {
		m0 |= uint64(1) << 24
	}
	if !(v.Numeric == nil) {
		m0 |= uint64(1) << 25
	}
	if v.GCPlan != nil {
		m0 |= uint64(1) << 26
	}
	if v.EntryPos != token.NoPos {
		m0 |= uint64(1) << 27
	}
	if v.CallRoots != nil {
		m0 |= uint64(1) << 28
	}
	if v.Trace != nil {
		m0 |= uint64(1) << 29
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codec_bytecodeMemoDescriptionEncode(e, &v.Memo)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__intEncode(e, &v.InjectReturns)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__registerEncode(e, &v.NamedResults)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringEncode(e, &v.Package)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecstringEncode(e, &v.Member)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Signature)
	}
	if m0&(uint64(1)<<7) != 0 {
		codecintEncode(e, &v.Args)
	}
	if m0&(uint64(1)<<8) != 0 {
		codecintEncode(e, &v.Results)
	}
	if m0&(uint64(1)<<9) != 0 {
		codecintEncode(e, &v.Env)
	}
	if m0&(uint64(1)<<10) != 0 {
		codec__bytecodeValueEncode(e, &v.Stack)
	}
	if m0&(uint64(1)<<11) != 0 {
		codec__intEncode(e, &v.Blocks)
	}
	if m0&(uint64(1)<<12) != 0 {
		codec__bytecodeInstructionEncode(e, &v.Code)
	}
	if m0&(uint64(1)<<14) != 0 {
		codecint32Encode(e, &v.RecoverPC)
	}
	if m0&(uint64(1)<<15) != 0 {
		codec__registerEncode(e, &v.CacheRegs)
	}
	if m0&(uint64(1)<<16) != 0 {
		codec___2_registerEncode(e, &v.ClearRanges)
	}
	if m0&(uint64(1)<<17) != 0 {
		codec__registerEncode(e, &v.LocalRefs)
	}
	if m0&(uint64(1)<<18) != 0 {
		codecregisterEncode(e, &v.ChildFrame)
	}
	if m0&(uint64(1)<<20) != 0 {
		codec____registerEncode(e, &v.GCRegs)
	}
	if m0&(uint64(1)<<21) != 0 {
		codecstringEncode(e, &v.NameMetadata)
	}
	if m0&(uint64(1)<<22) != 0 {
		codectoken_PositionEncode(e, &v.Entry)
	}
	if m0&(uint64(1)<<23) != 0 {
		codec__token_PosEncode(e, &v.Positions)
	}
	if m0&(uint64(1)<<25) != 0 {
		codec_bytecodeNumericInputEncode(e, &v.Numeric)
	}
	if m0&(uint64(1)<<26) != 0 {
		encodeGCPlan(e, v.GCPlan)
	}
	if m0&(uint64(1)<<27) != 0 {
		codectoken_PosEncode(e, &v.EntryPos)
	}
	if m0&(uint64(1)<<28) != 0 {
		codecCallRootsEncode(e, &v.CallRoots)
	}
	if m0&(uint64(1)<<29) != 0 {
		codec__bytecodeTracePointEncode(e, &v.Trace)
	}
}

func codecbytecodeFunctionDecode(d *bytecodeDataDecoder, v *Function) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>30 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codec_bytecodeMemoDescriptionDecode(d, &v.Memo)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__intDecode(d, &v.InjectReturns)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__registerDecode(d, &v.NamedResults)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringDecode(d, &v.Package)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecstringDecode(d, &v.Member)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Signature)
	}
	if m0&(uint64(1)<<7) != 0 {
		codecintDecode(d, &v.Args)
	}
	if m0&(uint64(1)<<8) != 0 {
		codecintDecode(d, &v.Results)
	}
	if m0&(uint64(1)<<9) != 0 {
		codecintDecode(d, &v.Env)
	}
	if m0&(uint64(1)<<10) != 0 {
		codec__bytecodeValueDecode(d, &v.Stack)
	}
	if m0&(uint64(1)<<11) != 0 {
		codec__intDecode(d, &v.Blocks)
	}
	if m0&(uint64(1)<<12) != 0 {
		codec__bytecodeInstructionDecode(d, &v.Code)
	}
	if m0&(uint64(1)<<13) != 0 {
		v.Recover = true
	}
	if m0&(uint64(1)<<14) != 0 {
		codecint32Decode(d, &v.RecoverPC)
	}
	if m0&(uint64(1)<<15) != 0 {
		codec__registerDecode(d, &v.CacheRegs)
	}
	if m0&(uint64(1)<<16) != 0 {
		codec___2_registerDecode(d, &v.ClearRanges)
	}
	if m0&(uint64(1)<<17) != 0 {
		codec__registerDecode(d, &v.LocalRefs)
	}
	if m0&(uint64(1)<<18) != 0 {
		codecregisterDecode(d, &v.ChildFrame)
	}
	if m0&(uint64(1)<<19) != 0 {
		v.HasGC = true
	}
	if m0&(uint64(1)<<20) != 0 {
		codec____registerDecode(d, &v.GCRegs)
	}
	if m0&(uint64(1)<<21) != 0 {
		codecstringDecode(d, &v.NameMetadata)
	}
	if m0&(uint64(1)<<22) != 0 {
		codectoken_PositionDecode(d, &v.Entry)
	}
	if m0&(uint64(1)<<23) != 0 {
		codec__token_PosDecode(d, &v.Positions)
	}
	if m0&(uint64(1)<<24) != 0 {
		v.InterfaceThunk = true
	}
	if m0&(uint64(1)<<25) != 0 {
		codec_bytecodeNumericInputDecode(d, &v.Numeric)
	}
	if m0&(uint64(1)<<26) != 0 {
		v.GCPlan = decodeGCPlan(d)
	}
	if m0&(uint64(1)<<27) != 0 {
		codectoken_PosDecode(d, &v.EntryPos)
	}
	if m0&(uint64(1)<<28) != 0 {
		codecCallRootsDecode(d, &v.CallRoots)
	}
	if m0&(uint64(1)<<29) != 0 {
		codec__bytecodeTracePointDecode(d, &v.Trace)
	}
}

func codec__bytecodeTracePointEncode(e *bytecodeDataEncoder, v *[]TracePoint) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 96) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeTracePointEncode(e, &(*v)[i])
	}
}

func codec__bytecodeTracePointDecode(d *bytecodeDataDecoder, v *[]TracePoint) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 96) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]TracePoint, int(n))
	for i := range *v {
		codecbytecodeTracePointDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTracePointZero(v *TracePoint) bool {
	return v.Text == "" && v.Instruction == "" && v.Comment == "" && v.Block == 0 && v.Returns == false
}

func codecbytecodeTracePointEncode(e *bytecodeDataEncoder, v *TracePoint) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Text == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Instruction == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Comment == "") {
		m0 |= uint64(1) << 2
	}
	if !(v.Block == 0) {
		m0 |= uint64(1) << 3
	}
	if !(v.Returns == false) {
		m0 |= uint64(1) << 4
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Text)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Instruction)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringEncode(e, &v.Comment)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecint32Encode(e, &v.Block)
	}
}

func codecbytecodeTracePointDecode(d *bytecodeDataDecoder, v *TracePoint) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>5 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Text)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Instruction)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringDecode(d, &v.Comment)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecint32Decode(d, &v.Block)
	}
	if m0&(uint64(1)<<4) != 0 {
		v.Returns = true
	}
}

func codecCallRootsEncode(e *bytecodeDataEncoder, v *map[int][]obj.Register) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 96) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	keys := make([]int, 0, len(*v))
	for k := range *v {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, k := range keys {
		if e.err != nil {
			return
		}
		x := (*v)[k]
		codecintEncode(e, &k)
		codec__registerEncode(e, &x)
	}
}

func codecCallRootsDecode(d *bytecodeDataDecoder, v *map[int][]obj.Register) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off)/2 || !d.charge(n, 96) {
		d.fail("invalid map length")
		return
	}
	*v = make(map[int][]obj.Register, int(n))
	for ; n > 0; n-- {
		var k int
		var x []obj.Register
		codecintDecode(d, &k)
		codec__registerDecode(d, &x)
		if d.err != nil {
			return
		}
		if _, ok := (*v)[k]; ok {
			d.fail("duplicate map key")
			return
		}
		(*v)[k] = x
	}
}

// The enclosing field bit represents the plan pointer; plan fields are positional.
func encodeGCPlan(e *bytecodeDataEncoder, v *GCPlan) {
	if !e.charge(1, 144) {
		return
	}
	codec__registerEncode(e, &v.Registers)
	codec__registerEncode(e, &v.Uses)
	codec__registerEncode(e, &v.Recover)
	encodeGCSlice(e, v.Blocks, 56, func(e *bytecodeDataEncoder, b *GCBlock) {
		codec__registerEncode(e, &b.LiveOut)
		encodeGCSlice(e, b.Transfers, 24, func(e *bytecodeDataEncoder, tr *GCTransfer) {
			codecregisterEncode(e, &tr.Def)
			codecintEncode(e, &tr.UseStart)
			codecintEncode(e, &tr.UseEnd)
		})
		if b.IsRecover {
			e.u(1)
		} else {
			e.u(0)
		}
	})
	encodeGCSlice(e, v.Points, 16, func(e *bytecodeDataEncoder, pt *GCPoint) {
		codecintEncode(e, &pt.Block)
		codecintEncode(e, &pt.Instr)
	})
	encodeGCSlice(e, v.Captures, 32, func(e *bytecodeDataEncoder, c *GCCapture) {
		codecintEncode(e, &c.Result)
		codec__intEncode(e, &c.Binds)
	})
}

func decodeGCPlan(d *bytecodeDataDecoder) *GCPlan {
	if !d.charge(1, 144) {
		return nil
	}
	var v GCPlan
	codec__registerDecode(d, &v.Registers)
	codec__registerDecode(d, &v.Uses)
	codec__registerDecode(d, &v.Recover)
	v.Blocks = decodeGCSlice(d, 56, func(d *bytecodeDataDecoder, b *GCBlock) {
		codec__registerDecode(d, &b.LiveOut)
		b.Transfers = decodeGCSlice(d, 24, func(d *bytecodeDataDecoder, tr *GCTransfer) {
			codecregisterDecode(d, &tr.Def)
			codecintDecode(d, &tr.UseStart)
			codecintDecode(d, &tr.UseEnd)
		})
		if n := d.u(); n > 1 {
			d.fail("invalid GC recovery flag")
		} else {
			b.IsRecover = n == 1
		}
	})
	v.Points = decodeGCSlice(d, 16, func(d *bytecodeDataDecoder, pt *GCPoint) {
		codecintDecode(d, &pt.Block)
		codecintDecode(d, &pt.Instr)
	})
	v.Captures = decodeGCSlice(d, 32, func(d *bytecodeDataDecoder, c *GCCapture) {
		codecintDecode(d, &c.Result)
		codec__intDecode(d, &c.Binds)
	})
	return &v
}

func encodeGCSlice[T any](e *bytecodeDataEncoder, v []T, size uint64, encode func(*bytecodeDataEncoder, *T)) {
	if v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(v)), size) {
		return
	}
	e.u(uint64(len(v)) + 1)
	for i := range v {
		if e.err != nil {
			return
		}
		encode(e, &v[i])
	}
}

func decodeGCSlice[T any](d *bytecodeDataDecoder, size uint64, decode func(*bytecodeDataDecoder, *T)) []T {
	n := d.u()
	if d.err != nil || n == 0 {
		return nil
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, size) {
		d.fail("invalid slice length")
		return nil
	}
	v := make([]T, int(n))
	for i := range v {
		decode(d, &v[i])
		if d.err != nil {
			return nil
		}
	}
	return v
}

func codec_bytecodeMemoDescriptionEncode(e *bytecodeDataEncoder, v **MemoDescription) {
	if *v == nil {
		e.u(0)
		return
	}
	e.u(1)
	if !e.charge(1, 80) {
		return
	}
	codecbytecodeMemoDescriptionEncode(e, *v)
}

func codec_bytecodeMemoDescriptionDecode(d *bytecodeDataDecoder, v **MemoDescription) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	if n != 1 {
		d.fail("invalid pointer")
		return
	}
	if !d.charge(1, 80) {
		return
	}
	*v = new(MemoDescription)
	codecbytecodeMemoDescriptionDecode(d, *v)
}

func codecbytecodeMemoDescriptionZero(v *MemoDescription) bool {
	return v.Kind == 0 && v.Returns == nil && v.Output == 0 && v.State == false && v.Receiver == nil && v.Updates == nil
}

func codecbytecodeMemoDescriptionEncode(e *bytecodeDataEncoder, v *MemoDescription) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == 0) {
		m0 |= uint64(1) << 0
	}
	if !(v.Returns == nil) {
		m0 |= uint64(1) << 1
	}
	if !(v.Output == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.State == false) {
		m0 |= uint64(1) << 3
	}
	if !(v.Receiver == nil) {
		m0 |= uint64(1) << 4
	}
	if !(v.Updates == nil) {
		m0 |= uint64(1) << 5
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Encode(e, &v.Kind)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__intEncode(e, &v.Returns)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecintEncode(e, &v.Output)
	}
	if m0&(uint64(1)<<4) != 0 {
		codec_bytecodeMemoReceiverEncode(e, &v.Receiver)
	}
	if m0&(uint64(1)<<5) != 0 {
		codec__bytecodeMemoReceiverUpdateEncode(e, &v.Updates)
	}
}

func codecbytecodeMemoDescriptionDecode(d *bytecodeDataDecoder, v *MemoDescription) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>6 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Decode(d, &v.Kind)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__intDecode(d, &v.Returns)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecintDecode(d, &v.Output)
	}
	if m0&(uint64(1)<<3) != 0 {
		v.State = true
	}
	if m0&(uint64(1)<<4) != 0 {
		codec_bytecodeMemoReceiverDecode(d, &v.Receiver)
	}
	if m0&(uint64(1)<<5) != 0 {
		codec__bytecodeMemoReceiverUpdateDecode(d, &v.Updates)
	}
}

func codecuint8Encode(e *bytecodeDataEncoder, v *uint8) {
	e.u(uint64(*v))
}

func codecuint8Decode(d *bytecodeDataDecoder, v *uint8) {
	n := d.u()
	x := uint8(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codec__intEncode(e *bytecodeDataEncoder, v *[]int) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 8) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecintEncode(e, &(*v)[i])
	}
}

func codec__intDecode(d *bytecodeDataDecoder, v *[]int) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]int, int(n))
	for i := range *v {
		codecintDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codec_bytecodeMemoReceiverEncode(e *bytecodeDataEncoder, v **MemoReceiver) {
	if *v == nil {
		e.u(0)
		return
	}
	e.u(1)
	if !e.charge(1, 120) {
		return
	}
	codecbytecodeMemoReceiverEncode(e, *v)
}

func codec_bytecodeMemoReceiverDecode(d *bytecodeDataDecoder, v **MemoReceiver) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	if n != 1 {
		d.fail("invalid pointer")
		return
	}
	if !d.charge(1, 120) {
		return
	}
	*v = new(MemoReceiver)
	codecbytecodeMemoReceiverDecode(d, *v)
}

func codecbytecodeMemoReceiverZero(v *MemoReceiver) bool {
	return v.Fields == nil && v.Additive == nil && v.Affine == nil && v.Bitwise == nil && v.Functions == nil
}

func codecbytecodeMemoReceiverEncode(e *bytecodeDataEncoder, v *MemoReceiver) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Fields == nil) {
		m0 |= uint64(1) << 0
	}
	if !(v.Additive == nil) {
		m0 |= uint64(1) << 1
	}
	if !(v.Affine == nil) {
		m0 |= uint64(1) << 2
	}
	if !(v.Bitwise == nil) {
		m0 |= uint64(1) << 3
	}
	if !(v.Functions == nil) {
		m0 |= uint64(1) << 4
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codec____intEncode(e, &v.Fields)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__boolEncode(e, &v.Additive)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__boolEncode(e, &v.Affine)
	}
	if m0&(uint64(1)<<3) != 0 {
		codec__boolEncode(e, &v.Bitwise)
	}
	if m0&(uint64(1)<<4) != 0 {
		codec__uint32Encode(e, &v.Functions)
	}
}

func codecbytecodeMemoReceiverDecode(d *bytecodeDataDecoder, v *MemoReceiver) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>5 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codec____intDecode(d, &v.Fields)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__boolDecode(d, &v.Additive)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__boolDecode(d, &v.Affine)
	}
	if m0&(uint64(1)<<3) != 0 {
		codec__boolDecode(d, &v.Bitwise)
	}
	if m0&(uint64(1)<<4) != 0 {
		codec__uint32Decode(d, &v.Functions)
	}
}

func codec____intEncode(e *bytecodeDataEncoder, v *[][]int) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 24) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codec__intEncode(e, &(*v)[i])
	}
}

func codec____intDecode(d *bytecodeDataDecoder, v *[][]int) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 24) {
		d.fail("invalid slice length")
		return
	}
	*v = make([][]int, int(n))
	for i := range *v {
		codec__intDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codec__boolEncode(e *bytecodeDataEncoder, v *[]bool) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 8) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecboolEncode(e, &(*v)[i])
	}
}

func codec__boolDecode(d *bytecodeDataDecoder, v *[]bool) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bool, int(n))
	for i := range *v {
		codecboolDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codec__uint32Encode(e *bytecodeDataEncoder, v *[]uint32) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 8) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecuint32Encode(e, &(*v)[i])
	}
}

func codec__uint32Decode(d *bytecodeDataDecoder, v *[]uint32) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]uint32, int(n))
	for i := range *v {
		codecuint32Decode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecuint32Encode(e *bytecodeDataEncoder, v *uint32) {
	e.u(uint64(*v))
}

func codecuint32Decode(d *bytecodeDataDecoder, v *uint32) {
	n := d.u()
	x := uint32(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codec__bytecodeMemoReceiverUpdateEncode(e *bytecodeDataEncoder, v *[]MemoReceiverUpdate) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 40) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeMemoReceiverUpdateEncode(e, &(*v)[i])
	}
}

func codec__bytecodeMemoReceiverUpdateDecode(d *bytecodeDataDecoder, v *[]MemoReceiverUpdate) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 40) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]MemoReceiverUpdate, int(n))
	for i := range *v {
		codecbytecodeMemoReceiverUpdateDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeMemoReceiverUpdateZero(v *MemoReceiverUpdate) bool {
	return v.PC == 0 && v.Field == 0 && v.Op == 0 && v.Operand == 0 && v.HasOperand == false
}

func codecbytecodeMemoReceiverUpdateEncode(e *bytecodeDataEncoder, v *MemoReceiverUpdate) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.PC == 0) {
		m0 |= uint64(1) << 0
	}
	if !(v.Field == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Op == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.Operand == 0) {
		m0 |= uint64(1) << 3
	}
	if !(v.HasOperand == false) {
		m0 |= uint64(1) << 4
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecintEncode(e, &v.PC)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecintEncode(e, &v.Field)
	}
	if m0&(uint64(1)<<2) != 0 {
		codectoken_TokenEncode(e, &v.Op)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecintEncode(e, &v.Operand)
	}
}

func codecbytecodeMemoReceiverUpdateDecode(d *bytecodeDataDecoder, v *MemoReceiverUpdate) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>5 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecintDecode(d, &v.PC)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecintDecode(d, &v.Field)
	}
	if m0&(uint64(1)<<2) != 0 {
		codectoken_TokenDecode(d, &v.Op)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecintDecode(d, &v.Operand)
	}
	if m0&(uint64(1)<<4) != 0 {
		v.HasOperand = true
	}
}

func codectoken_TokenEncode(e *bytecodeDataEncoder, v *token.Token) {
	x := int64(*v)
	e.u(uint64(x<<1) ^ uint64(x>>63))
}

func codectoken_TokenDecode(d *bytecodeDataDecoder, v *token.Token) {
	n := d.u()
	x := int64(n>>1) ^ -int64(n&1)
	y := token.Token(x)
	if int64(y) != x {
		d.fail("integer overflow")
		return
	}
	*v = y
}

func codec__registerEncode(e *bytecodeDataEncoder, v *[]obj.Register) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 8) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecregisterEncode(e, &(*v)[i])
	}
}

func codec__registerDecode(d *bytecodeDataDecoder, v *[]obj.Register) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]obj.Register, int(n))
	for i := range *v {
		codecregisterDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecregisterEncode(e *bytecodeDataEncoder, v *obj.Register) {
	x := int64(*v)
	e.u(uint64(x<<1) ^ uint64(x>>63))
}

func codecregisterDecode(d *bytecodeDataDecoder, v *obj.Register) {
	n := d.u()
	x := int64(n>>1) ^ -int64(n&1)
	y := obj.Register(x)
	if int64(y) != x {
		d.fail("integer overflow")
		return
	}
	*v = y
}

func codec__bytecodeValueEncode(e *bytecodeDataEncoder, v *[]Value) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 72) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeValueEncode(e, &(*v)[i])
	}
}

func codec__bytecodeValueDecode(d *bytecodeDataDecoder, v *[]Value) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 72) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]Value, int(n))
	for i := range *v {
		codecbytecodeValueDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeValueZero(v *Value) bool {
	return v.Kind == ValueInvalid && v.Type == 0 && v.Bits == 0 && v.Imag == 0 && v.Text == "" && v.Body == 0 && v.Env == nil
}

func codecbytecodeValueEncode(e *bytecodeDataEncoder, v *Value) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == ValueInvalid) {
		m0 |= uint64(1) << 0
	}
	if !(v.Type == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Bits == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.Imag == 0) {
		m0 |= uint64(1) << 3
	}
	if !(v.Text == "") {
		m0 |= uint64(1) << 4
	}
	if !(v.Body == 0) {
		m0 |= uint64(1) << 5
	}
	if !(v.Env == nil) {
		m0 |= uint64(1) << 6
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Encode(e, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<1) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecuint64Encode(e, &v.Bits)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecuint64Encode(e, &v.Imag)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringEncode(e, &v.Text)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecuint32Encode(e, &v.Body)
	}
	if m0&(uint64(1)<<6) != 0 {
		codec__bytecodeValueEncode(e, &v.Env)
	}
}

func codecbytecodeValueDecode(d *bytecodeDataDecoder, v *Value) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>7 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Decode(d, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<1) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecuint64Decode(d, &v.Bits)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecuint64Decode(d, &v.Imag)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringDecode(d, &v.Text)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecuint32Decode(d, &v.Body)
	}
	if m0&(uint64(1)<<6) != 0 {
		codec__bytecodeValueDecode(d, &v.Env)
	}
}

func codecuint64Encode(e *bytecodeDataEncoder, v *uint64) {
	e.u(uint64(*v))
}

func codecuint64Decode(d *bytecodeDataDecoder, v *uint64) {
	n := d.u()
	x := uint64(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codec__bytecodeInstructionEncode(e *bytecodeDataEncoder, v *[]Instruction) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), bytecodeInstructionBudget+bytecodeAuxBudget) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeInstructionEncode(e, &(*v)[i])
	}
}

func codec__bytecodeInstructionDecode(d *bytecodeDataDecoder, v *[]Instruction) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, bytecodeInstructionBudget) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]Instruction, int(n))
	for i := range *v {
		codecbytecodeInstructionDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeInstructionZero(v *Instruction) bool {
	return codecbytecodeSourceZero(&v.Source) && v.Op == 0 && v.Result == 0 && v.Args == nil && v.ArgKinds == nil && codecPackedAuxZero(v.Aux) && v.RuntimeResult == 0 && v.RuntimeArgs == nil && v.RuntimeBound == false
}

func codecbytecodeInstructionEncode(e *bytecodeDataEncoder, v *Instruction) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(codecbytecodeSourceZero(&v.Source)) {
		m0 |= uint64(1) << 0
	}
	if !(v.Op == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Result == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.Args == nil) {
		m0 |= uint64(1) << 3
	}
	if !(v.ArgKinds == nil) {
		m0 |= uint64(1) << 4
	}
	if !(codecPackedAuxZero(v.Aux)) {
		m0 |= uint64(1) << 5
	}
	if !(v.RuntimeResult == 0) {
		m0 |= uint64(1) << 6
	}
	if !(v.RuntimeArgs == nil) {
		m0 |= uint64(1) << 7
	}
	if !(v.RuntimeBound == false) {
		m0 |= uint64(1) << 8
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecbytecodeSourceEncode(e, &v.Source)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecinstructionOpcodeEncode(e, &v.Op)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecregisterEncode(e, &v.Result)
	}
	if m0&(uint64(1)<<3) != 0 {
		codec__registerEncode(e, &v.Args)
	}
	if m0&(uint64(1)<<4) != 0 {
		codec__operandKindEncode(e, &v.ArgKinds)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecPackedAuxEncode(e, v.Aux)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecregisterEncode(e, &v.RuntimeResult)
	}
	if m0&(uint64(1)<<7) != 0 {
		codec__registerEncode(e, &v.RuntimeArgs)
	}
}

func codecbytecodeInstructionDecode(d *bytecodeDataDecoder, v *Instruction) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>9 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecbytecodeSourceDecode(d, &v.Source)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecinstructionOpcodeDecode(d, &v.Op)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecregisterDecode(d, &v.Result)
	}
	if m0&(uint64(1)<<3) != 0 {
		codec__registerDecode(d, &v.Args)
	}
	if m0&(uint64(1)<<4) != 0 {
		codec__operandKindDecode(d, &v.ArgKinds)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecPackedAuxDecode(d, &v.Aux)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecregisterDecode(d, &v.RuntimeResult)
	}
	if m0&(uint64(1)<<7) != 0 {
		codec__registerDecode(d, &v.RuntimeArgs)
	}
	if m0&(uint64(1)<<8) != 0 {
		v.RuntimeBound = true
	}
}

func codecbytecodeSourceZero(v *obj.Source) bool {
	return v.Position == 0 && v.Text == "" && v.Function == "" && v.Opcode == 0
}

func codecbytecodeSourceEncode(e *bytecodeDataEncoder, v *obj.Source) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Position == 0) {
		m0 |= uint64(1) << 0
	}
	if !(v.Text == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Function == "") {
		m0 |= uint64(1) << 2
	}
	if !(v.Opcode == 0) {
		m0 |= uint64(1) << 3
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codectoken_PosEncode(e, &v.Position)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Text)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringEncode(e, &v.Function)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecuint16Encode(e, &v.Opcode)
	}
}

func codecbytecodeSourceDecode(d *bytecodeDataDecoder, v *obj.Source) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>4 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codectoken_PosDecode(d, &v.Position)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Text)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringDecode(d, &v.Function)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecuint16Decode(d, &v.Opcode)
	}
}

func codectoken_PosEncode(e *bytecodeDataEncoder, v *token.Pos) {
	x := int64(*v)
	e.u(uint64(x<<1) ^ uint64(x>>63))
}

func codectoken_PosDecode(d *bytecodeDataDecoder, v *token.Pos) {
	n := d.u()
	x := int64(n>>1) ^ -int64(n&1)
	y := token.Pos(x)
	if int64(y) != x {
		d.fail("integer overflow")
		return
	}
	*v = y
}

func codecuint16Encode(e *bytecodeDataEncoder, v *uint16) {
	e.u(uint64(*v))
}

func codecuint16Decode(d *bytecodeDataDecoder, v *uint16) {
	n := d.u()
	x := uint16(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codecinstructionOpcodeEncode(e *bytecodeDataEncoder, v *obj.Opcode) {
	e.u(uint64(*v))
}

func codecinstructionOpcodeDecode(d *bytecodeDataDecoder, v *obj.Opcode) {
	n := d.u()
	x := obj.Opcode(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codec__operandKindEncode(e *bytecodeDataEncoder, v *[]obj.OperandKind) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 8) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecoperandKindEncode(e, &(*v)[i])
	}
}

func codec__operandKindDecode(d *bytecodeDataDecoder, v *[]obj.OperandKind) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]obj.OperandKind, int(n))
	for i := range *v {
		codecoperandKindDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecoperandKindEncode(e *bytecodeDataEncoder, v *obj.OperandKind) {
	e.u(uint64(*v))
}

func codecoperandKindDecode(d *bytecodeDataDecoder, v *obj.OperandKind) {
	n := d.u()
	x := obj.OperandKind(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codecbytecodeAuxZero(v *Aux) bool {
	return v.Kind == AuxNone && v.Op == 0 && v.Type == 0 && v.RightType == 0 && v.Source == 0 && v.Target == 0 && v.Key == 0 && v.Element == 0 && v.Field == 0 && v.Chan == 0 && v.Address == 0 && v.Map == 0 && v.Signature == 0 && v.GoType == 0 && v.Flags == 0 && (codecbytecodeValueZero(&v.Values[0]) && codecbytecodeValueZero(&v.Values[1])) && v.Preds == nil && v.Results == 0 && v.Index == 0 && (v.Targets[0] == 0 && v.Targets[1] == 0) && v.JumpTarget == 0 && v.Registers == nil && v.RuntimeResults == nil && v.Edges == nil && v.RuntimeEdges == nil && v.ReceiverCache == 0 && v.RuntimeSource == 0 && v.RuntimeKey == 0 && v.RuntimeIndex == 0 && v.RuntimeLow == 0 && v.RuntimeHigh == 0 && v.RuntimeMax == 0 && v.RuntimeChan == 0 && v.RuntimeValue == 0 && v.RuntimeAddress == 0 && v.Offset == 0 && v.States == nil && v.Body == 0 && codecbytecodeCallAuxZero(&v.Call) && v.Symbol == "" && v.Method == "" && v.Error == "" && v.InterfaceArgs == nil && v.BuiltinConstant == 0 && codecbuiltinRuntimeRegistersZero(&v.BuiltinRuntime) && v.Pos == 0 && codecbytecodeDebugObjectZero(&v.Object) && v.Expr == ""
}

func codecbytecodeAuxEncode(e *bytecodeDataEncoder, v *Aux) {
	if v.Flags&^auxKnownFlags != 0 {
		e.fail("unknown auxiliary flags")
		return
	}
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == AuxNone) {
		m0 |= uint64(1) << 0
	}
	if !(v.Op == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Type == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.RightType == 0) {
		m0 |= uint64(1) << 3
	}
	if !(v.Source == 0) {
		m0 |= uint64(1) << 4
	}
	if !(v.Target == 0) {
		m0 |= uint64(1) << 5
	}
	if !(v.Key == 0) {
		m0 |= uint64(1) << 6
	}
	if !(v.Element == 0) {
		m0 |= uint64(1) << 7
	}
	if !(v.Field == 0) {
		m0 |= uint64(1) << 8
	}
	if !(v.Chan == 0) {
		m0 |= uint64(1) << 9
	}
	if !(v.Address == 0) {
		m0 |= uint64(1) << 10
	}
	if !(v.Map == 0) {
		m0 |= uint64(1) << 11
	}
	if !(v.Signature == 0) {
		m0 |= uint64(1) << 12
	}
	if !(v.GoType == 0) {
		m0 |= uint64(1) << 13
	}
	if !(v.Constant()[0] == false && v.Constant()[1] == false) {
		m0 |= uint64(1) << 14
	}
	if !(codecbytecodeValueZero(&v.Values[0]) && codecbytecodeValueZero(&v.Values[1])) {
		m0 |= uint64(1) << 15
	}
	if !(v.CommaOk() == false) {
		m0 |= uint64(1) << 16
	}
	if !(v.Global() == false) {
		m0 |= uint64(1) << 17
	}
	if !(v.Cached() == false) {
		m0 |= uint64(1) << 18
	}
	if !(v.Condition() == false) {
		m0 |= uint64(1) << 19
	}
	if !(v.BasicBool() == false) {
		m0 |= uint64(1) << 20
	}
	if !(v.IsString() == false) {
		m0 |= uint64(1) << 21
	}
	if !(v.MakeSliceCheck() == false) {
		m0 |= uint64(1) << 25
	}
	if !(v.Heap() == false) {
		m0 |= uint64(1) << 26
	}
	if !(v.Blocking() == false) {
		m0 |= uint64(1) << 27
	}
	if !(v.IsAddr() == false) {
		m0 |= uint64(1) << 28
	}
	if !(v.Preds == nil) {
		m0 |= uint64(1) << 29
	}
	if !(v.Results == 0) {
		m0 |= uint64(1) << 30
	}
	if !(v.Index == 0) {
		m0 |= uint64(1) << 31
	}
	if !(v.Targets[0] == 0 && v.Targets[1] == 0) {
		m0 |= uint64(1) << 32
	}
	if !(v.JumpTarget == 0) {
		m0 |= uint64(1) << 33
	}
	if !(v.Registers == nil) {
		m0 |= uint64(1) << 34
	}
	if !(v.RuntimeResults == nil) {
		m0 |= uint64(1) << 35
	}
	if !(v.Edges == nil) {
		m0 |= uint64(1) << 36
	}
	if !(v.RuntimeEdges == nil) {
		m0 |= uint64(1) << 37
	}
	if !(v.ReceiverCache == 0) {
		m0 |= uint64(1) << 38
	}
	if !(v.RuntimeSource == 0) {
		m0 |= uint64(1) << 39
	}
	if !(v.RuntimeKey == 0) {
		m0 |= uint64(1) << 40
	}
	if !(v.RuntimeIndex == 0) {
		m0 |= uint64(1) << 41
	}
	if !(v.RuntimeLow == 0) {
		m0 |= uint64(1) << 42
	}
	if !(v.RuntimeHigh == 0) {
		m0 |= uint64(1) << 43
	}
	if !(v.RuntimeMax == 0) {
		m0 |= uint64(1) << 44
	}
	if !(v.RuntimeChan == 0) {
		m0 |= uint64(1) << 45
	}
	if !(v.RuntimeValue == 0) {
		m0 |= uint64(1) << 46
	}
	if !(v.RuntimeAddress == 0) {
		m0 |= uint64(1) << 47
	}
	if !(v.Offset == 0) {
		m0 |= uint64(1) << 48
	}
	if !(v.States == nil) {
		m0 |= uint64(1) << 49
	}
	if !(v.Body == 0) {
		m0 |= uint64(1) << 50
	}
	if !(codecbytecodeCallAuxZero(&v.Call)) {
		m0 |= uint64(1) << 51
	}
	if !(v.Symbol == "") {
		m0 |= uint64(1) << 52
	}
	if !(v.Method == "") {
		m0 |= uint64(1) << 53
	}
	if !(v.Error == "") {
		m0 |= uint64(1) << 54
	}
	if !(v.InterfaceArgs == nil) {
		m0 |= uint64(1) << 55
	}
	if !(v.BuiltinConstant == 0) {
		m0 |= uint64(1) << 56
	}
	if !(codecbuiltinRuntimeRegistersZero(&v.BuiltinRuntime)) {
		m0 |= uint64(1) << 57
	}
	if !(v.Pos == 0) {
		m0 |= uint64(1) << 58
	}
	if !(codecbytecodeDebugObjectZero(&v.Object)) {
		m0 |= uint64(1) << 59
	}
	if !(v.Expr == "") {
		m0 |= uint64(1) << 60
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Encode(e, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<1) != 0 {
		codectoken_TokenEncode(e, &v.Op)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDEncode(e, &v.RightType)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Source)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Target)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Key)
	}
	if m0&(uint64(1)<<7) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Element)
	}
	if m0&(uint64(1)<<8) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Field)
	}
	if m0&(uint64(1)<<9) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Chan)
	}
	if m0&(uint64(1)<<10) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Address)
	}
	if m0&(uint64(1)<<11) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Map)
	}
	if m0&(uint64(1)<<12) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Signature)
	}
	if m0&(uint64(1)<<13) != 0 {
		codecbytecodeTypeIDEncode(e, &v.GoType)
	}
	if m0&(uint64(1)<<14) != 0 {
		constant := v.Constant()
		codec_2_boolEncode(e, &constant)
	}
	if m0&(uint64(1)<<15) != 0 {
		codec_2_bytecodeValueEncode(e, &v.Values)
	}
	if m0&(uint64(1)<<29) != 0 {
		codec__int32Encode(e, &v.Preds)
	}
	if m0&(uint64(1)<<30) != 0 {
		codecintEncode(e, &v.Results)
	}
	if m0&(uint64(1)<<31) != 0 {
		codecintEncode(e, &v.Index)
	}
	if m0&(uint64(1)<<32) != 0 {
		codec_2_int32Encode(e, &v.Targets)
	}
	if m0&(uint64(1)<<33) != 0 {
		codecint32Encode(e, &v.JumpTarget)
	}
	if m0&(uint64(1)<<34) != 0 {
		codec__registerEncode(e, &v.Registers)
	}
	if m0&(uint64(1)<<35) != 0 {
		codec__registerEncode(e, &v.RuntimeResults)
	}
	if m0&(uint64(1)<<36) != 0 {
		codec____registerEncode(e, &v.Edges)
	}
	if m0&(uint64(1)<<37) != 0 {
		codec____registerEncode(e, &v.RuntimeEdges)
	}
	if m0&(uint64(1)<<38) != 0 {
		codecregisterEncode(e, &v.ReceiverCache)
	}
	if m0&(uint64(1)<<39) != 0 {
		codecregisterEncode(e, &v.RuntimeSource)
	}
	if m0&(uint64(1)<<40) != 0 {
		codecregisterEncode(e, &v.RuntimeKey)
	}
	if m0&(uint64(1)<<41) != 0 {
		codecregisterEncode(e, &v.RuntimeIndex)
	}
	if m0&(uint64(1)<<42) != 0 {
		codecregisterEncode(e, &v.RuntimeLow)
	}
	if m0&(uint64(1)<<43) != 0 {
		codecregisterEncode(e, &v.RuntimeHigh)
	}
	if m0&(uint64(1)<<44) != 0 {
		codecregisterEncode(e, &v.RuntimeMax)
	}
	if m0&(uint64(1)<<45) != 0 {
		codecregisterEncode(e, &v.RuntimeChan)
	}
	if m0&(uint64(1)<<46) != 0 {
		codecregisterEncode(e, &v.RuntimeValue)
	}
	if m0&(uint64(1)<<47) != 0 {
		codecregisterEncode(e, &v.RuntimeAddress)
	}
	if m0&(uint64(1)<<48) != 0 {
		codecuintptrEncode(e, &v.Offset)
	}
	if m0&(uint64(1)<<49) != 0 {
		codec__bytecodeSelectStateEncode(e, &v.States)
	}
	if m0&(uint64(1)<<50) != 0 {
		codecuint32Encode(e, &v.Body)
	}
	if m0&(uint64(1)<<51) != 0 {
		codecbytecodeCallAuxEncode(e, &v.Call)
	}
	if m0&(uint64(1)<<52) != 0 {
		codecstringEncode(e, &v.Symbol)
	}
	if m0&(uint64(1)<<53) != 0 {
		codecstringEncode(e, &v.Method)
	}
	if m0&(uint64(1)<<54) != 0 {
		codecstringEncode(e, &v.Error)
	}
	if m0&(uint64(1)<<55) != 0 {
		codec__boolEncode(e, &v.InterfaceArgs)
	}
	if m0&(uint64(1)<<56) != 0 {
		codecuintptrEncode(e, &v.BuiltinConstant)
	}
	if m0&(uint64(1)<<57) != 0 {
		codecbuiltinRuntimeRegistersEncode(e, &v.BuiltinRuntime)
	}
	if m0&(uint64(1)<<58) != 0 {
		codectoken_PosEncode(e, &v.Pos)
	}
	if m0&(uint64(1)<<59) != 0 {
		codecbytecodeDebugObjectEncode(e, &v.Object)
	}
	if m0&(uint64(1)<<60) != 0 {
		codecstringEncode(e, &v.Expr)
	}
}

func codecbytecodeAuxDecode(d *bytecodeDataDecoder, v *Aux) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>61 != 0 || m0&(7<<22) != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Decode(d, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<1) != 0 {
		codectoken_TokenDecode(d, &v.Op)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDDecode(d, &v.RightType)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Source)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Target)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Key)
	}
	if m0&(uint64(1)<<7) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Element)
	}
	if m0&(uint64(1)<<8) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Field)
	}
	if m0&(uint64(1)<<9) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Chan)
	}
	if m0&(uint64(1)<<10) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Address)
	}
	if m0&(uint64(1)<<11) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Map)
	}
	if m0&(uint64(1)<<12) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Signature)
	}
	if m0&(uint64(1)<<13) != 0 {
		codecbytecodeTypeIDDecode(d, &v.GoType)
	}
	if m0&(uint64(1)<<14) != 0 {
		var constant [2]bool
		codec_2_boolDecode(d, &constant)
		v.SetConstant(constant)
	}
	if m0&(uint64(1)<<15) != 0 {
		codec_2_bytecodeValueDecode(d, &v.Values)
	}
	if m0&(uint64(1)<<16) != 0 {
		v.Flags |= AuxCommaOk
	}
	if m0&(uint64(1)<<17) != 0 {
		v.Flags |= AuxGlobal
	}
	if m0&(uint64(1)<<18) != 0 {
		v.Flags |= AuxCached
	}
	if m0&(uint64(1)<<19) != 0 {
		v.Flags |= AuxCondition
	}
	if m0&(uint64(1)<<20) != 0 {
		v.Flags |= AuxBasicBool
	}
	if m0&(uint64(1)<<21) != 0 {
		v.Flags |= AuxIsString
	}
	if m0&(uint64(1)<<25) != 0 {
		v.Flags |= AuxMakeSliceCheck
	}
	if m0&(uint64(1)<<26) != 0 {
		v.Flags |= AuxHeap
	}
	if m0&(uint64(1)<<27) != 0 {
		v.Flags |= AuxBlocking
	}
	if m0&(uint64(1)<<28) != 0 {
		v.Flags |= AuxIsAddr
	}
	if m0&(uint64(1)<<29) != 0 {
		codec__int32Decode(d, &v.Preds)
	}
	if m0&(uint64(1)<<30) != 0 {
		codecintDecode(d, &v.Results)
	}
	if m0&(uint64(1)<<31) != 0 {
		codecintDecode(d, &v.Index)
	}
	if m0&(uint64(1)<<32) != 0 {
		codec_2_int32Decode(d, &v.Targets)
	}
	if m0&(uint64(1)<<33) != 0 {
		codecint32Decode(d, &v.JumpTarget)
	}
	if m0&(uint64(1)<<34) != 0 {
		codec__registerDecode(d, &v.Registers)
	}
	if m0&(uint64(1)<<35) != 0 {
		codec__registerDecode(d, &v.RuntimeResults)
	}
	if m0&(uint64(1)<<36) != 0 {
		codec____registerDecode(d, &v.Edges)
	}
	if m0&(uint64(1)<<37) != 0 {
		codec____registerDecode(d, &v.RuntimeEdges)
	}
	if m0&(uint64(1)<<38) != 0 {
		codecregisterDecode(d, &v.ReceiverCache)
	}
	if m0&(uint64(1)<<39) != 0 {
		codecregisterDecode(d, &v.RuntimeSource)
	}
	if m0&(uint64(1)<<40) != 0 {
		codecregisterDecode(d, &v.RuntimeKey)
	}
	if m0&(uint64(1)<<41) != 0 {
		codecregisterDecode(d, &v.RuntimeIndex)
	}
	if m0&(uint64(1)<<42) != 0 {
		codecregisterDecode(d, &v.RuntimeLow)
	}
	if m0&(uint64(1)<<43) != 0 {
		codecregisterDecode(d, &v.RuntimeHigh)
	}
	if m0&(uint64(1)<<44) != 0 {
		codecregisterDecode(d, &v.RuntimeMax)
	}
	if m0&(uint64(1)<<45) != 0 {
		codecregisterDecode(d, &v.RuntimeChan)
	}
	if m0&(uint64(1)<<46) != 0 {
		codecregisterDecode(d, &v.RuntimeValue)
	}
	if m0&(uint64(1)<<47) != 0 {
		codecregisterDecode(d, &v.RuntimeAddress)
	}
	if m0&(uint64(1)<<48) != 0 {
		codecuintptrDecode(d, &v.Offset)
	}
	if m0&(uint64(1)<<49) != 0 {
		codec__bytecodeSelectStateDecode(d, &v.States)
	}
	if m0&(uint64(1)<<50) != 0 {
		codecuint32Decode(d, &v.Body)
	}
	if m0&(uint64(1)<<51) != 0 {
		codecbytecodeCallAuxDecode(d, &v.Call)
	}
	if m0&(uint64(1)<<52) != 0 {
		codecstringDecode(d, &v.Symbol)
	}
	if m0&(uint64(1)<<53) != 0 {
		codecstringDecode(d, &v.Method)
	}
	if m0&(uint64(1)<<54) != 0 {
		codecstringDecode(d, &v.Error)
	}
	if m0&(uint64(1)<<55) != 0 {
		codec__boolDecode(d, &v.InterfaceArgs)
	}
	if m0&(uint64(1)<<56) != 0 {
		codecuintptrDecode(d, &v.BuiltinConstant)
	}
	if m0&(uint64(1)<<57) != 0 {
		codecbuiltinRuntimeRegistersDecode(d, &v.BuiltinRuntime)
	}
	if m0&(uint64(1)<<58) != 0 {
		codectoken_PosDecode(d, &v.Pos)
	}
	if m0&(uint64(1)<<59) != 0 {
		codecbytecodeDebugObjectDecode(d, &v.Object)
	}
	if m0&(uint64(1)<<60) != 0 {
		codecstringDecode(d, &v.Expr)
	}
}

func codec_2_boolEncode(e *bytecodeDataEncoder, v *[2]bool) {
	for i := range *v {
		codecboolEncode(e, &(*v)[i])
	}
}

func codec_2_boolDecode(d *bytecodeDataDecoder, v *[2]bool) {
	for i := range *v {
		codecboolDecode(d, &(*v)[i])
	}
}

func codec_2_bytecodeValueEncode(e *bytecodeDataEncoder, v *[2]Value) {
	for i := range *v {
		codecbytecodeValueEncode(e, &(*v)[i])
	}
}

func codec_2_bytecodeValueDecode(d *bytecodeDataDecoder, v *[2]Value) {
	for i := range *v {
		codecbytecodeValueDecode(d, &(*v)[i])
	}
}

func codec__int32Encode(e *bytecodeDataEncoder, v *[]int32) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 8) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecint32Encode(e, &(*v)[i])
	}
}

func codec__int32Decode(d *bytecodeDataDecoder, v *[]int32) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]int32, int(n))
	for i := range *v {
		codecint32Decode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecint32Encode(e *bytecodeDataEncoder, v *int32) {
	x := int64(*v)
	e.u(uint64(x<<1) ^ uint64(x>>63))
}

func codecint32Decode(d *bytecodeDataDecoder, v *int32) {
	n := d.u()
	x := int64(n>>1) ^ -int64(n&1)
	y := int32(x)
	if int64(y) != x {
		d.fail("integer overflow")
		return
	}
	*v = y
}

func codec_2_int32Encode(e *bytecodeDataEncoder, v *[2]int32) {
	for i := range *v {
		codecint32Encode(e, &(*v)[i])
	}
}

func codec_2_int32Decode(d *bytecodeDataDecoder, v *[2]int32) {
	for i := range *v {
		codecint32Decode(d, &(*v)[i])
	}
}

func codec____registerEncode(e *bytecodeDataEncoder, v *[][]obj.Register) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 24) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codec__registerEncode(e, &(*v)[i])
	}
}

func codec____registerDecode(d *bytecodeDataDecoder, v *[][]obj.Register) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 24) {
		d.fail("invalid slice length")
		return
	}
	*v = make([][]obj.Register, int(n))
	for i := range *v {
		codec__registerDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecuintptrEncode(e *bytecodeDataEncoder, v *uintptr) {
	e.u(uint64(*v))
}

func codecuintptrDecode(d *bytecodeDataDecoder, v *uintptr) {
	n := d.u()
	x := uintptr(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codec__bytecodeSelectStateEncode(e *bytecodeDataEncoder, v *[]SelectState) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 24) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeSelectStateEncode(e, &(*v)[i])
	}
}

func codec__bytecodeSelectStateDecode(d *bytecodeDataDecoder, v *[]SelectState) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 24) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]SelectState, int(n))
	for i := range *v {
		codecbytecodeSelectStateDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeSelectStateZero(v *SelectState) bool {
	return v.Chan == 0 && v.Send == 0 && v.Dir == 0
}

func codecbytecodeSelectStateEncode(e *bytecodeDataEncoder, v *SelectState) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Chan == 0) {
		m0 |= uint64(1) << 0
	}
	if !(v.Send == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Dir == 0) {
		m0 |= uint64(1) << 2
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Chan)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Send)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecreflect_SelectDirEncode(e, &v.Dir)
	}
}

func codecbytecodeSelectStateDecode(d *bytecodeDataDecoder, v *SelectState) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>3 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Chan)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Send)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecreflect_SelectDirDecode(d, &v.Dir)
	}
}

func codecreflect_SelectDirEncode(e *bytecodeDataEncoder, v *reflect.SelectDir) {
	x := int64(*v)
	e.u(uint64(x<<1) ^ uint64(x>>63))
}

func codecreflect_SelectDirDecode(d *bytecodeDataDecoder, v *reflect.SelectDir) {
	n := d.u()
	x := int64(n>>1) ^ -int64(n&1)
	y := reflect.SelectDir(x)
	if int64(y) != x {
		d.fail("integer overflow")
		return
	}
	*v = y
}

func codecbytecodeCallAuxZero(v *CallAux) bool {
	return v.DeferStack == 0 && v.Kind == 0 && v.Signature == 0 && v.Target == 0 && v.Arguments == nil && v.Name == "" && v.ExtractResults == nil && codeccallRuntimeRegistersZero(&v.Runtime)
}

func codecbytecodeCallAuxEncode(e *bytecodeDataEncoder, v *CallAux) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.DeferStack == 0) {
		m0 |= uint64(1) << 0
	}
	if !(v.Kind == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Signature == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.Target == 0) {
		m0 |= uint64(1) << 3
	}
	if !(v.Arguments == nil) {
		m0 |= uint64(1) << 4
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 5
	}
	if !(v.ExtractResults == nil) {
		m0 |= uint64(1) << 6
	}
	if !(codeccallRuntimeRegistersZero(&v.Runtime)) {
		m0 |= uint64(1) << 7
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecregisterEncode(e, &v.DeferStack)
	}
	if m0&(uint64(1)<<1) != 0 {
		codeccallKindEncode(e, &v.Kind)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Signature)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecregisterEncode(e, &v.Target)
	}
	if m0&(uint64(1)<<4) != 0 {
		codec__registerEncode(e, &v.Arguments)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<6) != 0 {
		codec__registerEncode(e, &v.ExtractResults)
	}
	if m0&(uint64(1)<<7) != 0 {
		codeccallRuntimeRegistersEncode(e, &v.Runtime)
	}
}

func codecbytecodeCallAuxDecode(d *bytecodeDataDecoder, v *CallAux) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>8 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecregisterDecode(d, &v.DeferStack)
	}
	if m0&(uint64(1)<<1) != 0 {
		codeccallKindDecode(d, &v.Kind)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Signature)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecregisterDecode(d, &v.Target)
	}
	if m0&(uint64(1)<<4) != 0 {
		codec__registerDecode(d, &v.Arguments)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<6) != 0 {
		codec__registerDecode(d, &v.ExtractResults)
	}
	if m0&(uint64(1)<<7) != 0 {
		codeccallRuntimeRegistersDecode(d, &v.Runtime)
	}
}

func codeccallKindEncode(e *bytecodeDataEncoder, v *obj.CallKind) {
	e.u(uint64(*v))
}

func codeccallKindDecode(d *bytecodeDataDecoder, v *obj.CallKind) {
	n := d.u()
	x := obj.CallKind(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codeccallRuntimeRegistersZero(v *CallRegisters) bool {
	return v.DeferStack == 0 && v.Target == 0 && v.Arguments == nil && v.ExtractResults == nil
}

func codeccallRuntimeRegistersEncode(e *bytecodeDataEncoder, v *CallRegisters) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.DeferStack == 0) {
		m0 |= uint64(1) << 0
	}
	if !(v.Target == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Arguments == nil) {
		m0 |= uint64(1) << 2
	}
	if !(v.ExtractResults == nil) {
		m0 |= uint64(1) << 3
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecregisterEncode(e, &v.DeferStack)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecregisterEncode(e, &v.Target)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__registerEncode(e, &v.Arguments)
	}
	if m0&(uint64(1)<<3) != 0 {
		codec__registerEncode(e, &v.ExtractResults)
	}
}

func codeccallRuntimeRegistersDecode(d *bytecodeDataDecoder, v *CallRegisters) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>4 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecregisterDecode(d, &v.DeferStack)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecregisterDecode(d, &v.Target)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__registerDecode(d, &v.Arguments)
	}
	if m0&(uint64(1)<<3) != 0 {
		codec__registerDecode(d, &v.ExtractResults)
	}
}

func codecbuiltinRuntimeRegistersZero(v *BuiltinRegisters) bool {
	return v.Arguments == nil && v.Result == 0 && v.Bound == false
}

func codecbuiltinRuntimeRegistersEncode(e *bytecodeDataEncoder, v *BuiltinRegisters) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Arguments == nil) {
		m0 |= uint64(1) << 0
	}
	if !(v.Result == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Bound == false) {
		m0 |= uint64(1) << 2
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codec__registerEncode(e, &v.Arguments)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecregisterEncode(e, &v.Result)
	}
}

func codecbuiltinRuntimeRegistersDecode(d *bytecodeDataDecoder, v *BuiltinRegisters) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>3 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codec__registerDecode(d, &v.Arguments)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecregisterDecode(d, &v.Result)
	}
	if m0&(uint64(1)<<2) != 0 {
		v.Bound = true
	}
}

func codecbytecodeDebugObjectZero(v *DebugObject) bool {
	return v.Kind == DebugObjectNone && v.Name == "" && v.PackagePath == "" && v.PackageName == "" && v.Constant == "" && v.Pos == 0 && v.Type == 0
}

func codecbytecodeDebugObjectEncode(e *bytecodeDataEncoder, v *DebugObject) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == DebugObjectNone) {
		m0 |= uint64(1) << 0
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.PackagePath == "") {
		m0 |= uint64(1) << 2
	}
	if !(v.PackageName == "") {
		m0 |= uint64(1) << 3
	}
	if !(v.Constant == "") {
		m0 |= uint64(1) << 4
	}
	if !(v.Pos == 0) {
		m0 |= uint64(1) << 5
	}
	if !(v.Type == 0) {
		m0 |= uint64(1) << 6
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Encode(e, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringEncode(e, &v.PackagePath)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecstringEncode(e, &v.PackageName)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringEncode(e, &v.Constant)
	}
	if m0&(uint64(1)<<5) != 0 {
		codectoken_PosEncode(e, &v.Pos)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
}

func codecbytecodeDebugObjectDecode(d *bytecodeDataDecoder, v *DebugObject) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>7 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecuint8Decode(d, (*uint8)(&v.Kind))
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringDecode(d, &v.PackagePath)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecstringDecode(d, &v.PackageName)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringDecode(d, &v.Constant)
	}
	if m0&(uint64(1)<<5) != 0 {
		codectoken_PosDecode(d, &v.Pos)
	}
	if m0&(uint64(1)<<6) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
}

func codec___2_registerEncode(e *bytecodeDataEncoder, v *[][2]obj.Register) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 16) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codec_2_registerEncode(e, &(*v)[i])
	}
}

func codec___2_registerDecode(d *bytecodeDataDecoder, v *[][2]obj.Register) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 16) {
		d.fail("invalid slice length")
		return
	}
	*v = make([][2]obj.Register, int(n))
	for i := range *v {
		codec_2_registerDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codec_2_registerEncode(e *bytecodeDataEncoder, v *[2]obj.Register) {
	for i := range *v {
		codecregisterEncode(e, &(*v)[i])
	}
}

func codec_2_registerDecode(d *bytecodeDataDecoder, v *[2]obj.Register) {
	for i := range *v {
		codecregisterDecode(d, &(*v)[i])
	}
}

func codectoken_PositionZero(v *token.Position) bool {
	return v.Filename == "" && v.Offset == 0 && v.Line == 0 && v.Column == 0
}

func codectoken_PositionEncode(e *bytecodeDataEncoder, v *token.Position) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Filename == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Offset == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Line == 0) {
		m0 |= uint64(1) << 2
	}
	if !(v.Column == 0) {
		m0 |= uint64(1) << 3
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Filename)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecintEncode(e, &v.Offset)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecintEncode(e, &v.Line)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecintEncode(e, &v.Column)
	}
}

func codectoken_PositionDecode(d *bytecodeDataDecoder, v *token.Position) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>4 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Filename)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecintDecode(d, &v.Offset)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecintDecode(d, &v.Line)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecintDecode(d, &v.Column)
	}
}

func codec__token_PosEncode(e *bytecodeDataEncoder, v *[]token.Pos) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 8) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codectoken_PosEncode(e, &(*v)[i])
	}
}

func codec__token_PosDecode(d *bytecodeDataDecoder, v *[]token.Pos) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]token.Pos, int(n))
	for i := range *v {
		codectoken_PosDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codec_bytecodeNumericInputEncode(e *bytecodeDataEncoder, v **NumericInput) {
	if *v == nil {
		e.u(0)
		return
	}
	e.u(1)
	if !e.charge(1, 56) {
		return
	}
	codecbytecodeNumericInputEncode(e, *v)
}

func codec_bytecodeNumericInputDecode(d *bytecodeDataDecoder, v **NumericInput) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	if n != 1 {
		d.fail("invalid pointer")
		return
	}
	if !d.charge(1, 56) {
		return
	}
	*v = new(NumericInput)
	codecbytecodeNumericInputDecode(d, *v)
}

func codecbytecodeNumericInputZero(v *NumericInput) bool {
	return v.Types == nil && v.Results == nil && v.Boundaries == nil
}

func codecbytecodeNumericInputEncode(e *bytecodeDataEncoder, v *NumericInput) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Types == nil) {
		m0 |= uint64(1) << 0
	}
	if !(v.Results == nil) {
		m0 |= uint64(1) << 1
	}
	if !(v.Boundaries == nil) {
		m0 |= uint64(1) << 2
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecmap_register_bytecodeTypeIDEncode(e, &v.Types)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__bytecodeTypeIDEncode(e, &v.Results)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__bytecodeBoundaryEncode(e, &v.Boundaries)
	}
}

func codecbytecodeNumericInputDecode(d *bytecodeDataDecoder, v *NumericInput) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>3 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecmap_register_bytecodeTypeIDDecode(d, &v.Types)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__bytecodeTypeIDDecode(d, &v.Results)
	}
	if m0&(uint64(1)<<2) != 0 {
		codec__bytecodeBoundaryDecode(d, &v.Boundaries)
	}
}

func codecmap_register_bytecodeTypeIDEncode(e *bytecodeDataEncoder, v *map[obj.Register]TypeID) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 80) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	keys := make([]obj.Register, 0, len(*v))
	for k := range *v {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, k := range keys {
		if e.err != nil {
			return
		}
		x := (*v)[k]
		codecregisterEncode(e, &k)
		codecbytecodeTypeIDEncode(e, &x)
	}
}

func codecmap_register_bytecodeTypeIDDecode(d *bytecodeDataDecoder, v *map[obj.Register]TypeID) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off)/2 || !d.charge(n, 80) {
		d.fail("invalid map length")
		return
	}
	*v = make(map[obj.Register]TypeID, int(n))
	for ; n > 0; n-- {
		var k obj.Register
		var x TypeID
		codecregisterDecode(d, &k)
		codecbytecodeTypeIDDecode(d, &x)
		if d.err != nil {
			return
		}
		if _, ok := (*v)[k]; ok {
			d.fail("duplicate map key")
			return
		}
		(*v)[k] = x
	}
}

func codec__bytecodeBoundaryEncode(e *bytecodeDataEncoder, v *[]Boundary) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 48) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeBoundaryEncode(e, &(*v)[i])
	}
}

func codec__bytecodeBoundaryDecode(d *bytecodeDataDecoder, v *[]Boundary) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 48) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]Boundary, int(n))
	for i := range *v {
		codecbytecodeBoundaryDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeBoundaryZero(v *Boundary) bool { return v.Reads == nil && v.Writes == nil }

func codecbytecodeBoundaryEncode(e *bytecodeDataEncoder, v *Boundary) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Reads == nil) {
		m0 |= uint64(1) << 0
	}
	if !(v.Writes == nil) {
		m0 |= uint64(1) << 1
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codec__registerEncode(e, &v.Reads)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__registerEncode(e, &v.Writes)
	}
}

func codecbytecodeBoundaryDecode(d *bytecodeDataDecoder, v *Boundary) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>2 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codec__registerDecode(d, &v.Reads)
	}
	if m0&(uint64(1)<<1) != 0 {
		codec__registerDecode(d, &v.Writes)
	}
}

func codec__bytecodeGlobalEncode(e *bytecodeDataEncoder, v *[]Global) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 64) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeGlobalEncode(e, &(*v)[i])
	}
}

func codec__bytecodeGlobalDecode(d *bytecodeDataDecoder, v *[]Global) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 64) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]Global, int(n))
	for i := range *v {
		codecbytecodeGlobalDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeGlobalZero(v *Global) bool {
	return v.Name == "" && v.Type == 0 && v.Alias == "" && v.External == false && v.Host == false && v.Binding == ""
}

func codecbytecodeGlobalEncode(e *bytecodeDataEncoder, v *Global) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Name == "") {
		m0 |= uint64(1) << 0
	}
	if !(v.Type == 0) {
		m0 |= uint64(1) << 1
	}
	if !(v.Alias == "") {
		m0 |= uint64(1) << 2
	}
	if !(v.External == false) {
		m0 |= uint64(1) << 3
	}
	if v.Host {
		m0 |= uint64(1) << 4
	}
	if v.Binding != "" {
		m0 |= uint64(1) << 5
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringEncode(e, &v.Alias)
	}
	if m0&(uint64(1)<<5) != 0 {
		codecstringEncode(e, &v.Binding)
	}
}

func codecbytecodeGlobalDecode(d *bytecodeDataDecoder, v *Global) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>6 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringDecode(d, &v.Alias)
	}
	if m0&(uint64(1)<<3) != 0 {
		v.External = true
	}
	if m0&(uint64(1)<<4) != 0 {
		v.Host = true
	}
	if m0&(uint64(1)<<5) != 0 {
		codecstringDecode(d, &v.Binding)
	}
}

func codec__bytecodeMethodEncode(e *bytecodeDataEncoder, v *[]Method) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 32) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	for i := range *v {
		if e.err != nil {
			return
		}
		codecbytecodeMethodEncode(e, &(*v)[i])
	}
}

func codec__bytecodeMethodDecode(d *bytecodeDataDecoder, v *[]Method) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 32) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]Method, int(n))
	for i := range *v {
		codecbytecodeMethodDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeMethodZero(v *Method) bool {
	return v.Type == 0 && v.Name == "" && v.Function == 0
}

func codecbytecodeMethodEncode(e *bytecodeDataEncoder, v *Method) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Type == 0) {
		m0 |= uint64(1) << 0
	}
	if !(v.Name == "") {
		m0 |= uint64(1) << 1
	}
	if !(v.Function == 0) {
		m0 |= uint64(1) << 2
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecuint32Encode(e, &v.Function)
	}
}

func codecbytecodeMethodDecode(d *bytecodeDataDecoder, v *Method) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>3 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecuint32Decode(d, &v.Function)
	}
}

func codecPackedAuxZero(p PackedAux) bool { a := p.Expand(); return codecbytecodeAuxZero(&a) }
func codecPackedAuxEncode(e *bytecodeDataEncoder, p PackedAux) {
	a := p.Expand()
	codecbytecodeAuxEncode(e, &a)
}
func codecPackedAuxDecode(d *bytecodeDataDecoder, p *PackedAux) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	start, budget := d.off, d.budget
	m0 := d.u()
	if m0>>61 != 0 || m0&(7<<22) != 0 {
		d.fail("unknown field")
		return
	}
	var kind AuxKind
	if m0&1 != 0 {
		codecuint8Decode(d, (*uint8)(&kind))
	}
	if d.err != nil {
		return
	}
	switch kind {
	case AuxBinaryOp:
		if m0 & ^uint64(49167) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedBinary)
		if m0&(uint64(1)<<1) != 0 {
			codectoken_TokenDecode(d, &v.Op)
		}
		if m0&(uint64(1)<<2) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Type)
		}
		if m0&(uint64(1)<<3) != 0 {
			codecbytecodeTypeIDDecode(d, &v.RightType)
		}
		if m0&(uint64(1)<<14) != 0 {
			codec_2_boolDecode(d, &v.Constant)
		}
		if m0&(uint64(1)<<15) != 0 {
			codec_2_bytecodeValueDecode(d, &v.Values)
		}
		*p = PackedAux{kind, v}
		return
	case AuxUnaryOp:
		if m0 & ^uint64(245767) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedUnary)
		if m0&(uint64(1)<<1) != 0 {
			codectoken_TokenDecode(d, &v.Op)
		}
		if m0&(uint64(1)<<2) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Type)
		}
		if m0&(uint64(1)<<14) != 0 {
			codec_2_boolDecode(d, &v.Constant)
		}
		if m0&(uint64(1)<<15) != 0 {
			codec_2_bytecodeValueDecode(d, &v.Values)
		}
		if m0&(uint64(1)<<16) != 0 {
			v.CommaOk = true
		}
		if m0&(uint64(1)<<17) != 0 {
			v.Global = true
		}
		*p = PackedAux{kind, v}
		return
	case AuxPhi:
		if m0 & ^uint64(258234908673) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedPhi)
		if m0&(uint64(1)<<29) != 0 {
			codec__int32Decode(d, &v.Preds)
		}
		if m0&(uint64(1)<<34) != 0 {
			codec__registerDecode(d, &v.Registers)
		}
		if m0&(uint64(1)<<35) != 0 {
			codec__registerDecode(d, &v.RuntimeResults)
		}
		if m0&(uint64(1)<<36) != 0 {
			codec____registerDecode(d, &v.Edges)
		}
		if m0&(uint64(1)<<37) != 0 {
			codec____registerDecode(d, &v.RuntimeEdges)
		}
		*p = PackedAux{kind, v}
		return
	case AuxJump:
		if m0 & ^uint64(8589934593) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedJump)
		if m0&(uint64(1)<<33) != 0 {
			codecint32Decode(d, &v.JumpTarget)
		}
		*p = PackedAux{kind, v}
		return
	case AuxIf:
		if m0 & ^uint64(4296556545) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedIf)
		if m0&(uint64(1)<<14) != 0 {
			codec_2_boolDecode(d, &v.Constant)
		}
		if m0&(uint64(1)<<19) != 0 {
			v.Condition = true
		}
		if m0&(uint64(1)<<20) != 0 {
			v.BasicBool = true
		}
		if m0&(uint64(1)<<32) != 0 {
			codec_2_int32Decode(d, &v.Targets)
		}
		*p = PackedAux{kind, v}
		return
	case AuxReturn:
		if m0 & ^uint64(35433480193) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedReturn)
		if m0&(uint64(1)<<30) != 0 {
			codecintDecode(d, &v.Results)
		}
		if m0&(uint64(1)<<35) != 0 {
			codec__registerDecode(d, &v.RuntimeResults)
		}
		*p = PackedAux{kind, v}
		return
	case AuxExtract:
		if m0 & ^uint64(2147483649) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedExtract)
		if m0&(uint64(1)<<31) != 0 {
			codecintDecode(d, &v.Index)
		}
		*p = PackedAux{kind, v}
		return
	case AuxNext:
		if m0 & ^uint64(2097153) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedNext)
		if m0&(uint64(1)<<21) != 0 {
			v.IsString = true
		}
		*p = PackedAux{kind, v}
		return
	case AuxField:
		if m0 & ^uint64(282301758177553) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedField)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<8) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Field)
		}
		if m0&(uint64(1)<<18) != 0 {
			v.Cached = true
		}
		if m0&(uint64(1)<<31) != 0 {
			codecintDecode(d, &v.Index)
		}
		if m0&(uint64(1)<<38) != 0 {
			codecregisterDecode(d, &v.ReceiverCache)
		}
		if m0&(uint64(1)<<39) != 0 {
			codecregisterDecode(d, &v.RuntimeSource)
		}
		if m0&(uint64(1)<<48) != 0 {
			codecuintptrDecode(d, &v.Offset)
		}
		*p = PackedAux{kind, v}
		return
	case AuxLookup:
		if m0 & ^uint64(1649267507409) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedLookup)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<6) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Key)
		}
		if m0&(uint64(1)<<7) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Element)
		}
		if m0&(uint64(1)<<16) != 0 {
			v.CommaOk = true
		}
		if m0&(uint64(1)<<39) != 0 {
			codecregisterDecode(d, &v.RuntimeSource)
		}
		if m0&(uint64(1)<<40) != 0 {
			codecregisterDecode(d, &v.RuntimeKey)
		}
		*p = PackedAux{kind, v}
		return
	case AuxIndex:
		if m0 & ^uint64(2748779069489) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedIndex)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<5) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Target)
		}
		if m0&(uint64(1)<<39) != 0 {
			codecregisterDecode(d, &v.RuntimeSource)
		}
		if m0&(uint64(1)<<41) != 0 {
			codecregisterDecode(d, &v.RuntimeIndex)
		}
		*p = PackedAux{kind, v}
		return
	case AuxSlice:
		if m0 & ^uint64(31336114946097) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedSlice)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<5) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Target)
		}
		if m0&(uint64(1)<<25) != 0 {
			v.MakeSliceCheck = true
		}
		if m0&(uint64(1)<<39) != 0 {
			codecregisterDecode(d, &v.RuntimeSource)
		}
		if m0&(uint64(1)<<42) != 0 {
			codecregisterDecode(d, &v.RuntimeLow)
		}
		if m0&(uint64(1)<<43) != 0 {
			codecregisterDecode(d, &v.RuntimeHigh)
		}
		if m0&(uint64(1)<<44) != 0 {
			codecregisterDecode(d, &v.RuntimeMax)
		}
		*p = PackedAux{kind, v}
		return
	case AuxRange:
		if m0 & ^uint64(209) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedRange)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<6) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Key)
		}
		if m0&(uint64(1)<<7) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Element)
		}
		*p = PackedAux{kind, v}
		return
	case AuxTypeAssert:
		if m0 & ^uint64(549755887665) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedAssert)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<5) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Target)
		}
		if m0&(uint64(1)<<13) != 0 {
			codecbytecodeTypeIDDecode(d, &v.GoType)
		}
		if m0&(uint64(1)<<16) != 0 {
			v.CommaOk = true
		}
		if m0&(uint64(1)<<39) != 0 {
			codecregisterDecode(d, &v.RuntimeSource)
		}
		*p = PackedAux{kind, v}
		return
	case AuxConversion:
		if m0 & ^uint64(549755813937) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedConversion)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<5) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Target)
		}
		if m0&(uint64(1)<<39) != 0 {
			codecregisterDecode(d, &v.RuntimeSource)
		}
		*p = PackedAux{kind, v}
		return
	case AuxCreation:
		if m0 & ^uint64(67108897) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedCreation)
		if m0&(uint64(1)<<5) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Target)
		}
		if m0&(uint64(1)<<26) != 0 {
			v.Heap = true
		}
		*p = PackedAux{kind, v}
		return
	case AuxSend:
		if m0 & ^uint64(105553116267013) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedSend)
		if m0&(uint64(1)<<2) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Type)
		}
		if m0&(uint64(1)<<9) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Chan)
		}
		if m0&(uint64(1)<<45) != 0 {
			codecregisterDecode(d, &v.RuntimeChan)
		}
		if m0&(uint64(1)<<46) != 0 {
			codecregisterDecode(d, &v.RuntimeValue)
		}
		*p = PackedAux{kind, v}
		return
	case AuxStore:
		if m0 & ^uint64(211106232534021) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedStore)
		if m0&(uint64(1)<<2) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Type)
		}
		if m0&(uint64(1)<<10) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Address)
		}
		if m0&(uint64(1)<<46) != 0 {
			codecregisterDecode(d, &v.RuntimeValue)
		}
		if m0&(uint64(1)<<47) != 0 {
			codecregisterDecode(d, &v.RuntimeAddress)
		}
		*p = PackedAux{kind, v}
		return
	case AuxMapUpdate:
		if m0 & ^uint64(2117) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedMap)
		if m0&(uint64(1)<<2) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Type)
		}
		if m0&(uint64(1)<<6) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Key)
		}
		if m0&(uint64(1)<<11) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Map)
		}
		*p = PackedAux{kind, v}
		return
	case AuxPanic:
		if m0 & ^uint64(70368744177669) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedPanic)
		if m0&(uint64(1)<<2) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Type)
		}
		if m0&(uint64(1)<<46) != 0 {
			codecregisterDecode(d, &v.RuntimeValue)
		}
		*p = PackedAux{kind, v}
		return
	case AuxClosure:
		if m0 & ^uint64(1125917086715905) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedClosure)
		if m0&(uint64(1)<<12) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Signature)
		}
		if m0&(uint64(1)<<34) != 0 {
			codec__registerDecode(d, &v.Registers)
		}
		if m0&(uint64(1)<<50) != 0 {
			codecuint32Decode(d, &v.Body)
		}
		*p = PackedAux{kind, v}
		return
	case AuxCallSite, AuxCall, AuxDirectCall, AuxExternalCall, AuxDynamicCall, AuxClosureCall, AuxInvokeCall, AuxBuiltinCall, AuxBodyCall:
		if m0 & ^uint64(287104493424738305) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedCall)
		if m0&(uint64(1)<<34) != 0 {
			codec__registerDecode(d, &v.Registers)
		}
		if m0&(uint64(1)<<50) != 0 {
			codecuint32Decode(d, &v.Body)
		}
		if m0&(uint64(1)<<51) != 0 {
			codecbytecodeCallAuxDecode(d, &v.Call)
		}
		if m0&(uint64(1)<<52) != 0 {
			codecstringDecode(d, &v.Symbol)
		}
		if m0&(uint64(1)<<53) != 0 {
			codecstringDecode(d, &v.Method)
		}
		if m0&(uint64(1)<<54) != 0 {
			codecstringDecode(d, &v.Error)
		}
		if m0&(uint64(1)<<55) != 0 {
			codec__boolDecode(d, &v.InterfaceArgs)
		}
		if m0&(uint64(1)<<56) != 0 {
			codecuintptrDecode(d, &v.BuiltinConstant)
		}
		if m0&(uint64(1)<<57) != 0 {
			codecbuiltinRuntimeRegistersDecode(d, &v.BuiltinRuntime)
		}
		*p = PackedAux{kind, v}
		return
	case AuxSelect:
		if m0 & ^uint64(562950087639041) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedSelect)
		if m0&(uint64(1)<<27) != 0 {
			v.Blocking = true
		}
		if m0&(uint64(1)<<49) != 0 {
			codec__bytecodeSelectStateDecode(d, &v.States)
		}
		*p = PackedAux{kind, v}
		return
	case AuxInstructionDebugRef:
		if m0 & ^uint64(2017612633330417665) != 0 {
			break
		}
		if !d.charge(1, bytecodeAuxBudget) {
			return
		}
		v := bytecodeAuxSlot(&d.PackedDebug)
		if m0&(uint64(1)<<28) != 0 {
			v.IsAddr = true
		}
		if m0&(uint64(1)<<58) != 0 {
			codectoken_PosDecode(d, &v.Pos)
		}
		if m0&(uint64(1)<<59) != 0 {
			codecbytecodeDebugObjectDecode(d, &v.Object)
		}
		if m0&(uint64(1)<<60) != 0 {
			codecstringDecode(d, &v.Expr)
		}
		*p = PackedAux{kind, v}
		return
	}
	// Replay the full descriptor path with matching resource accounting.
	d.off, d.budget = start, budget
	d.depth--
	d.nodes--
	var a Aux
	codecbytecodeAuxDecode(d, &a)
	d.depth++
	if d.err == nil && d.charge(1, bytecodeAuxBudget) {
		*p = PackAux(a)
	}
}

// Auxiliary records are allocated in typed blocks; references keep prior blocks
// alive when the decoder advances to the next one.
func bytecodeAuxSlot[T any](slots *[]T) *T {
	if len(*slots) == 0 {
		*slots = make([]T, 64)
	}
	out := &(*slots)[0]
	*slots = (*slots)[1:]
	return out
}
