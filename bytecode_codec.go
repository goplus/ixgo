//go:build instruction

package ixgo

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"go/token"
	"reflect"
	"sort"
)

// The payload is schema-specific: fields use declaration-order bitmap bits,
// integers use unsigned/zigzag varints, and containers use length+1 (zero is nil).
// Unknown bits, noncanonical varints, duplicate map keys and trailing bytes fail.
// Keep the typed routines below in sync with the wire structs.
const (
	bytecodeCodecDepth  = 128
	bytecodeCodecNodes  = 4 << 20
	bytecodeCodecBudget = 256 << 20
)

type bytecodeDataEncoder struct {
	data         []byte
	err          error
	depth, nodes int
	budget       uint64
}
type bytecodeDataDecoder struct {
	bytecodePackedBinary     []bytecodePackedBinary
	bytecodePackedUnary      []bytecodePackedUnary
	bytecodePackedPhi        []bytecodePackedPhi
	bytecodePackedJump       []bytecodePackedJump
	bytecodePackedIf         []bytecodePackedIf
	bytecodePackedReturn     []bytecodePackedReturn
	bytecodePackedExtract    []bytecodePackedExtract
	bytecodePackedNext       []bytecodePackedNext
	bytecodePackedField      []bytecodePackedField
	bytecodePackedLookup     []bytecodePackedLookup
	bytecodePackedIndex      []bytecodePackedIndex
	bytecodePackedSlice      []bytecodePackedSlice
	bytecodePackedRange      []bytecodePackedRange
	bytecodePackedAssert     []bytecodePackedAssert
	bytecodePackedConversion []bytecodePackedConversion
	bytecodePackedCreation   []bytecodePackedCreation
	bytecodePackedSend       []bytecodePackedSend
	bytecodePackedStore      []bytecodePackedStore
	bytecodePackedMap        []bytecodePackedMap
	bytecodePackedPanic      []bytecodePackedPanic
	bytecodePackedClosure    []bytecodePackedClosure
	bytecodePackedCall       []bytecodePackedCall
	bytecodePackedSelect     []bytecodePackedSelect
	bytecodePackedDebug      []bytecodePackedDebug

	data         []byte
	off          int
	err          error
	depth, nodes int
	budget       uint64
}

func encodeBytecodeProgram(p *bytecodeProgram) ([]byte, error) {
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
func decodeBytecodeProgram(data []byte) (bytecodeProgram, error) {
	var p bytecodeProgram
	if len(data) > maxBytecodeSize {
		return p, fmt.Errorf("ixgo bytecode codec: payload exceeds limit")
	}
	d := bytecodeDataDecoder{data: data, budget: bytecodeCodecBudget}
	codecbytecodeProgramDecode(&d, &p)
	if d.err == nil && d.off != len(data) {
		d.fail("trailing payload")
	}
	if d.err != nil {
		return bytecodeProgram{}, d.err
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
	if len(e.data) > maxBytecodeSize-n {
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
	if len(v) > maxBytecodeSize || uint64(len(v)) > e.budget {
		e.fail("string limit")
		return
	}
	e.budget -= uint64(len(v))
	e.u(uint64(len(v)))
	if e.err != nil {
		return
	}
	if len(v) > maxBytecodeSize-len(e.data) {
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

func codecbytecodeProgramZero(v *bytecodeProgram) bool {
	return v.RuntimeTypeNames == nil && v.FileSet == nil && v.Externals == nil && v.Members == nil && v.Version == 0 && v.GoVersion == "" && v.GOOS == "" && v.GOARCH == "" && v.Compiler == "" && v.Mode == 0 && v.Main == "" && v.Packages == nil && codecbytecodeTypeTableZero(&v.Types) && v.Functions == nil && v.Globals == nil && v.Methods == nil && v.GC == false
}

func codecbytecodeProgramEncode(e *bytecodeDataEncoder, v *bytecodeProgram) {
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
		codecjson_RawMessageEncode(e, &v.FileSet)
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

func codecbytecodeProgramDecode(d *bytecodeDataDecoder, v *bytecodeProgram) {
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
		codecjson_RawMessageDecode(d, &v.FileSet)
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

func codec__bytecodeRuntimeNameEncode(e *bytecodeDataEncoder, v *[]bytecodeRuntimeName) {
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

func codec__bytecodeRuntimeNameDecode(d *bytecodeDataDecoder, v *[]bytecodeRuntimeName) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 40) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeRuntimeName, int(n))
	for i := range *v {
		codecbytecodeRuntimeNameDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeRuntimeNameZero(v *bytecodeRuntimeName) bool {
	return v.Type == 0 && v.Name == "" && v.Package == ""
}

func codecbytecodeRuntimeNameEncode(e *bytecodeDataEncoder, v *bytecodeRuntimeName) {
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

func codecbytecodeRuntimeNameDecode(d *bytecodeDataDecoder, v *bytecodeRuntimeName) {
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

func codecbytecodeTypeIDEncode(e *bytecodeDataEncoder, v *bytecodeTypeID) {
	e.u(uint64(*v))
}

func codecbytecodeTypeIDDecode(d *bytecodeDataDecoder, v *bytecodeTypeID) {
	n := d.u()
	x := bytecodeTypeID(n)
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

func codecjson_RawMessageEncode(e *bytecodeDataEncoder, v *json.RawMessage) {
	if *v == nil {
		e.u(0)
		return
	}
	if len(*v) > maxBytecodeSize || uint64(len(*v)) > e.budget {
		e.fail("byte slice limit")
		return
	}
	e.budget -= uint64(len(*v))
	e.u(uint64(len(*v)) + 1)
	if e.err != nil {
		return
	}
	if len(*v) > maxBytecodeSize-len(e.data) {
		e.fail("payload exceeds limit")
		return
	}
	e.data = append(e.data, (*v)...)
}

func codecjson_RawMessageDecode(d *bytecodeDataDecoder, v *json.RawMessage) {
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
	*v = make(json.RawMessage, int(n))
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

func codec__bytecodeExternalEncode(e *bytecodeDataEncoder, v *[]bytecodeExternal) {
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
		codecbytecodeExternalEncode(e, &(*v)[i])
	}
}

func codec__bytecodeExternalDecode(d *bytecodeDataDecoder, v *[]bytecodeExternal) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 64) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeExternal, int(n))
	for i := range *v {
		codecbytecodeExternalDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeExternalZero(v *bytecodeExternal) bool {
	return v.Symbol == "" && v.Package == "" && v.Name == "" && v.Receiver == 0 && v.Signature == 0
}

func codecbytecodeExternalEncode(e *bytecodeDataEncoder, v *bytecodeExternal) {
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

func codecbytecodeExternalDecode(d *bytecodeDataDecoder, v *bytecodeExternal) {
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
}

func codec__bytecodeMemberEncode(e *bytecodeDataEncoder, v *[]bytecodeMember) {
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
		codecbytecodeMemberEncode(e, &(*v)[i])
	}
}

func codec__bytecodeMemberDecode(d *bytecodeDataDecoder, v *[]bytecodeMember) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 72) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeMember, int(n))
	for i := range *v {
		codecbytecodeMemberDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeMemberZero(v *bytecodeMember) bool {
	return v.Package == "" && v.Name == "" && v.Kind == "" && v.Type == 0 && v.Value == ""
}

func codecbytecodeMemberEncode(e *bytecodeDataEncoder, v *bytecodeMember) {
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
	if !(v.Kind == "") {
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
		codecstringEncode(e, &v.Kind)
	}
	if m0&(uint64(1)<<3) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Type)
	}
	if m0&(uint64(1)<<4) != 0 {
		codecstringEncode(e, &v.Value)
	}
}

func codecbytecodeMemberDecode(d *bytecodeDataDecoder, v *bytecodeMember) {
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
		codecstringDecode(d, &v.Kind)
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

func codec__bytecodePackageEncode(e *bytecodeDataEncoder, v *[]bytecodePackage) {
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

func codec__bytecodePackageDecode(d *bytecodeDataDecoder, v *[]bytecodePackage) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 40) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodePackage, int(n))
	for i := range *v {
		codecbytecodePackageDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodePackageZero(v *bytecodePackage) bool {
	return v.Path == "" && v.Name == "" && v.Host == false
}

func codecbytecodePackageEncode(e *bytecodeDataEncoder, v *bytecodePackage) {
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

func codecbytecodePackageDecode(d *bytecodeDataDecoder, v *bytecodePackage) {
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

func codecbytecodeTypeTableZero(v *bytecodeTypeTable) bool {
	return v.Types == nil && v.Packages == nil
}

func codecbytecodeTypeTableEncode(e *bytecodeDataEncoder, v *bytecodeTypeTable) {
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

func codecbytecodeTypeTableDecode(d *bytecodeDataDecoder, v *bytecodeTypeTable) {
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

func codec__bytecodeTypeNodeEncode(e *bytecodeDataEncoder, v *[]bytecodeTypeNode) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 248) {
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

func codec__bytecodeTypeNodeDecode(d *bytecodeDataDecoder, v *[]bytecodeTypeNode) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 248) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeTypeNode, int(n))
	for i := range *v {
		codecbytecodeTypeNodeDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTypeNodeZero(v *bytecodeTypeNode) bool {
	return v.Kind == "" && v.Name == "" && v.Package == "" && v.Scope == 0 && v.Basic == 0 && v.Len == 0 && v.Dir == 0 && v.Elem == 0 && v.Key == 0 && v.Underlying == 0 && v.Fields == nil && v.Params == nil && v.Results == nil && v.Receiver == nil && v.Variadic == false && v.Methods == nil && v.Embeddeds == nil && v.Implicit == false
}

func codecbytecodeTypeNodeEncode(e *bytecodeDataEncoder, v *bytecodeTypeNode) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == "") {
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
	if !(v.Receiver == nil) {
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
		codecstringEncode(e, &v.Kind)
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
		codec_bytecodeTypeVarEncode(e, &v.Receiver)
	}
	if m0&(uint64(1)<<15) != 0 {
		codec__bytecodeTypeMethodEncode(e, &v.Methods)
	}
	if m0&(uint64(1)<<16) != 0 {
		codec__bytecodeTypeIDEncode(e, &v.Embeddeds)
	}
}

func codecbytecodeTypeNodeDecode(d *bytecodeDataDecoder, v *bytecodeTypeNode) {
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
		codecstringDecode(d, &v.Kind)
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
		codec_bytecodeTypeVarDecode(d, &v.Receiver)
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

func codec__bytecodeTypeVarEncode(e *bytecodeDataEncoder, v *[]bytecodeTypeVar) {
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

func codec__bytecodeTypeVarDecode(d *bytecodeDataDecoder, v *[]bytecodeTypeVar) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 64) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeTypeVar, int(n))
	for i := range *v {
		codecbytecodeTypeVarDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTypeVarZero(v *bytecodeTypeVar) bool {
	return v.Name == "" && v.Package == "" && v.Type == 0 && v.Embedded == false && v.Tag == ""
}

func codecbytecodeTypeVarEncode(e *bytecodeDataEncoder, v *bytecodeTypeVar) {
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

func codecbytecodeTypeVarDecode(d *bytecodeDataDecoder, v *bytecodeTypeVar) {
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

func codec_bytecodeTypeVarEncode(e *bytecodeDataEncoder, v **bytecodeTypeVar) {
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

func codec_bytecodeTypeVarDecode(d *bytecodeDataDecoder, v **bytecodeTypeVar) {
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
	*v = new(bytecodeTypeVar)
	codecbytecodeTypeVarDecode(d, *v)
}

func codec__bytecodeTypeMethodEncode(e *bytecodeDataEncoder, v *[]bytecodeTypeMethod) {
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

func codec__bytecodeTypeMethodDecode(d *bytecodeDataDecoder, v *[]bytecodeTypeMethod) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 40) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeTypeMethod, int(n))
	for i := range *v {
		codecbytecodeTypeMethodDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTypeMethodZero(v *bytecodeTypeMethod) bool {
	return v.Name == "" && v.Package == "" && v.Signature == 0
}

func codecbytecodeTypeMethodEncode(e *bytecodeDataEncoder, v *bytecodeTypeMethod) {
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
	if !(v.Signature == 0) {
		m0 |= uint64(1) << 2
	}
	e.u(m0)
	if m0&(uint64(1)<<0) != 0 {
		codecstringEncode(e, &v.Name)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringEncode(e, &v.Package)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDEncode(e, &v.Signature)
	}
}

func codecbytecodeTypeMethodDecode(d *bytecodeDataDecoder, v *bytecodeTypeMethod) {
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
		codecstringDecode(d, &v.Name)
	}
	if m0&(uint64(1)<<1) != 0 {
		codecstringDecode(d, &v.Package)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecbytecodeTypeIDDecode(d, &v.Signature)
	}
}

func codec__bytecodeTypeIDEncode(e *bytecodeDataEncoder, v *[]bytecodeTypeID) {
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

func codec__bytecodeTypeIDDecode(d *bytecodeDataDecoder, v *[]bytecodeTypeID) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeTypeID, int(n))
	for i := range *v {
		codecbytecodeTypeIDDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codec__bytecodeTypePackageEncode(e *bytecodeDataEncoder, v *[]bytecodeTypePackage) {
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

func codec__bytecodeTypePackageDecode(d *bytecodeDataDecoder, v *[]bytecodeTypePackage) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 32) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeTypePackage, int(n))
	for i := range *v {
		codecbytecodeTypePackageDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeTypePackageZero(v *bytecodeTypePackage) bool { return v.Path == "" && v.Name == "" }

func codecbytecodeTypePackageEncode(e *bytecodeDataEncoder, v *bytecodeTypePackage) {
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

func codecbytecodeTypePackageDecode(d *bytecodeDataDecoder, v *bytecodeTypePackage) {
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

func codec__bytecodeFunctionEncode(e *bytecodeDataEncoder, v *[]bytecodeFunction) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 432) {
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

func codec__bytecodeFunctionDecode(d *bytecodeDataDecoder, v *[]bytecodeFunction) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 432) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeFunction, int(n))
	for i := range *v {
		codecbytecodeFunctionDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeFunctionZero(v *bytecodeFunction) bool {
	return v.Memo == nil && v.InjectReturns == nil && v.NamedResults == nil && v.Name == "" && v.Package == "" && v.Member == "" && v.Signature == 0 && v.Args == 0 && v.Results == 0 && v.Env == 0 && v.Stack == nil && v.Blocks == nil && v.Code == nil && v.Recover == false && v.RecoverPC == 0 && v.CacheRegs == nil && v.ClearRanges == nil && v.LocalRefs == nil && v.ChildFrame == 0 && v.HasGC == false && v.GCRegs == nil && v.NameMetadata == "" && codectoken_PositionZero(&v.Entry) && v.Positions == nil && v.InterfaceThunk == false && v.Numeric == nil
}

func codecbytecodeFunctionEncode(e *bytecodeDataEncoder, v *bytecodeFunction) {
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
}

func codecbytecodeFunctionDecode(d *bytecodeDataDecoder, v *bytecodeFunction) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>26 != 0 {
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
}

func codec_bytecodeMemoDescriptionEncode(e *bytecodeDataEncoder, v **bytecodeMemoDescription) {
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

func codec_bytecodeMemoDescriptionDecode(d *bytecodeDataDecoder, v **bytecodeMemoDescription) {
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
	*v = new(bytecodeMemoDescription)
	codecbytecodeMemoDescriptionDecode(d, *v)
}

func codecbytecodeMemoDescriptionZero(v *bytecodeMemoDescription) bool {
	return v.Kind == 0 && v.Returns == nil && v.Output == 0 && v.State == false && v.Receiver == nil && v.Updates == nil
}

func codecbytecodeMemoDescriptionEncode(e *bytecodeDataEncoder, v *bytecodeMemoDescription) {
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

func codecbytecodeMemoDescriptionDecode(d *bytecodeDataDecoder, v *bytecodeMemoDescription) {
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

func codec_bytecodeMemoReceiverEncode(e *bytecodeDataEncoder, v **bytecodeMemoReceiver) {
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

func codec_bytecodeMemoReceiverDecode(d *bytecodeDataDecoder, v **bytecodeMemoReceiver) {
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
	*v = new(bytecodeMemoReceiver)
	codecbytecodeMemoReceiverDecode(d, *v)
}

func codecbytecodeMemoReceiverZero(v *bytecodeMemoReceiver) bool {
	return v.Fields == nil && v.Additive == nil && v.Affine == nil && v.Bitwise == nil && v.Functions == nil
}

func codecbytecodeMemoReceiverEncode(e *bytecodeDataEncoder, v *bytecodeMemoReceiver) {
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

func codecbytecodeMemoReceiverDecode(d *bytecodeDataDecoder, v *bytecodeMemoReceiver) {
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

func codec__bytecodeMemoReceiverUpdateEncode(e *bytecodeDataEncoder, v *[]bytecodeMemoReceiverUpdate) {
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

func codec__bytecodeMemoReceiverUpdateDecode(d *bytecodeDataDecoder, v *[]bytecodeMemoReceiverUpdate) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 40) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeMemoReceiverUpdate, int(n))
	for i := range *v {
		codecbytecodeMemoReceiverUpdateDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeMemoReceiverUpdateZero(v *bytecodeMemoReceiverUpdate) bool {
	return v.PC == 0 && v.Field == 0 && v.Op == 0 && v.Operand == 0 && v.HasOperand == false
}

func codecbytecodeMemoReceiverUpdateEncode(e *bytecodeDataEncoder, v *bytecodeMemoReceiverUpdate) {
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

func codecbytecodeMemoReceiverUpdateDecode(d *bytecodeDataDecoder, v *bytecodeMemoReceiverUpdate) {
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

func codec__registerEncode(e *bytecodeDataEncoder, v *[]register) {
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

func codec__registerDecode(d *bytecodeDataDecoder, v *[]register) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]register, int(n))
	for i := range *v {
		codecregisterDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecregisterEncode(e *bytecodeDataEncoder, v *register) {
	x := int64(*v)
	e.u(uint64(x<<1) ^ uint64(x>>63))
}

func codecregisterDecode(d *bytecodeDataDecoder, v *register) {
	n := d.u()
	x := int64(n>>1) ^ -int64(n&1)
	y := register(x)
	if int64(y) != x {
		d.fail("integer overflow")
		return
	}
	*v = y
}

func codec__bytecodeValueEncode(e *bytecodeDataEncoder, v *[]bytecodeValue) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 88) {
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

func codec__bytecodeValueDecode(d *bytecodeDataDecoder, v *[]bytecodeValue) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 88) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeValue, int(n))
	for i := range *v {
		codecbytecodeValueDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeValueZero(v *bytecodeValue) bool {
	return v.Kind == "" && v.Type == 0 && v.Bits == 0 && v.Imag == 0 && v.Text == "" && v.Body == 0 && v.Env == nil
}

func codecbytecodeValueEncode(e *bytecodeDataEncoder, v *bytecodeValue) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == "") {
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
		codecstringEncode(e, &v.Kind)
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

func codecbytecodeValueDecode(d *bytecodeDataDecoder, v *bytecodeValue) {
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
		codecstringDecode(d, &v.Kind)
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

func codec__bytecodeInstructionEncode(e *bytecodeDataEncoder, v *[]bytecodeInstruction) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 1248) {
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

func codec__bytecodeInstructionDecode(d *bytecodeDataDecoder, v *[]bytecodeInstruction) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 184) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeInstruction, int(n))
	for i := range *v {
		codecbytecodeInstructionDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeInstructionZero(v *bytecodeInstruction) bool {
	return codecbytecodeSourceZero(&v.Source) && v.Op == 0 && v.Result == 0 && v.Args == nil && v.ArgKinds == nil && codecPackedAuxZero(v.Aux) && v.RuntimeResult == 0 && v.RuntimeArgs == nil && v.RuntimeBound == false
}

func codecbytecodeInstructionEncode(e *bytecodeDataEncoder, v *bytecodeInstruction) {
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

func codecbytecodeInstructionDecode(d *bytecodeDataDecoder, v *bytecodeInstruction) {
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

func codecbytecodeSourceZero(v *bytecodeSource) bool {
	return v.Position == 0 && v.Text == "" && v.Function == "" && v.Opcode == 0
}

func codecbytecodeSourceEncode(e *bytecodeDataEncoder, v *bytecodeSource) {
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

func codecbytecodeSourceDecode(d *bytecodeDataDecoder, v *bytecodeSource) {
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

func codecinstructionOpcodeEncode(e *bytecodeDataEncoder, v *instructionOpcode) {
	e.u(uint64(*v))
}

func codecinstructionOpcodeDecode(d *bytecodeDataDecoder, v *instructionOpcode) {
	n := d.u()
	x := instructionOpcode(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codec__operandKindEncode(e *bytecodeDataEncoder, v *[]operandKind) {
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

func codec__operandKindDecode(d *bytecodeDataDecoder, v *[]operandKind) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 8) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]operandKind, int(n))
	for i := range *v {
		codecoperandKindDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecoperandKindEncode(e *bytecodeDataEncoder, v *operandKind) {
	e.u(uint64(*v))
}

func codecoperandKindDecode(d *bytecodeDataDecoder, v *operandKind) {
	n := d.u()
	x := operandKind(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codecbytecodeAuxZero(v *bytecodeAux) bool {
	return v.Kind == "" && v.Op == 0 && v.Type == 0 && v.RightType == 0 && v.Source == 0 && v.Target == 0 && v.Key == 0 && v.Element == 0 && v.Field == 0 && v.Chan == 0 && v.Address == 0 && v.Map == 0 && v.Signature == 0 && v.GoType == 0 && (v.Constant[0] == false && v.Constant[1] == false) && (codecbytecodeValueZero(&v.Values[0]) && codecbytecodeValueZero(&v.Values[1])) && v.CommaOk == false && v.Global == false && v.Cached == false && v.Condition == false && v.BasicBool == false && v.IsString == false && v.Low == false && v.High == false && v.Max == false && v.MakeSliceCheck == false && v.Heap == false && v.Blocking == false && v.IsAddr == false && v.Preds == nil && v.Results == 0 && v.Index == 0 && (v.Targets[0] == 0 && v.Targets[1] == 0) && v.JumpTarget == 0 && v.Registers == nil && v.RuntimeResults == nil && v.Edges == nil && v.RuntimeEdges == nil && v.ReceiverCache == 0 && v.RuntimeSource == 0 && v.RuntimeKey == 0 && v.RuntimeIndex == 0 && v.RuntimeLow == 0 && v.RuntimeHigh == 0 && v.RuntimeMax == 0 && v.RuntimeChan == 0 && v.RuntimeValue == 0 && v.RuntimeAddress == 0 && v.Offset == 0 && v.States == nil && v.Body == 0 && codecbytecodeCallAuxZero(&v.Call) && v.Symbol == "" && v.Method == "" && v.Error == "" && v.InterfaceArgs == nil && v.BuiltinConstant == 0 && codecbuiltinRuntimeRegistersZero(&v.BuiltinRuntime) && v.Pos == 0 && codecbytecodeDebugObjectZero(&v.Object) && v.Expr == ""
}

func codecbytecodeAuxEncode(e *bytecodeDataEncoder, v *bytecodeAux) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == "") {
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
	if !(v.Constant[0] == false && v.Constant[1] == false) {
		m0 |= uint64(1) << 14
	}
	if !(codecbytecodeValueZero(&v.Values[0]) && codecbytecodeValueZero(&v.Values[1])) {
		m0 |= uint64(1) << 15
	}
	if !(v.CommaOk == false) {
		m0 |= uint64(1) << 16
	}
	if !(v.Global == false) {
		m0 |= uint64(1) << 17
	}
	if !(v.Cached == false) {
		m0 |= uint64(1) << 18
	}
	if !(v.Condition == false) {
		m0 |= uint64(1) << 19
	}
	if !(v.BasicBool == false) {
		m0 |= uint64(1) << 20
	}
	if !(v.IsString == false) {
		m0 |= uint64(1) << 21
	}
	if !(v.Low == false) {
		m0 |= uint64(1) << 22
	}
	if !(v.High == false) {
		m0 |= uint64(1) << 23
	}
	if !(v.Max == false) {
		m0 |= uint64(1) << 24
	}
	if !(v.MakeSliceCheck == false) {
		m0 |= uint64(1) << 25
	}
	if !(v.Heap == false) {
		m0 |= uint64(1) << 26
	}
	if !(v.Blocking == false) {
		m0 |= uint64(1) << 27
	}
	if !(v.IsAddr == false) {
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
		codecstringEncode(e, &v.Kind)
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
		codec_2_boolEncode(e, &v.Constant)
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

func codecbytecodeAuxDecode(d *bytecodeDataDecoder, v *bytecodeAux) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	m0 := d.u()
	if m0>>61 != 0 {
		d.fail("unknown field")
		return
	}
	if m0&(uint64(1)<<0) != 0 {
		codecstringDecode(d, &v.Kind)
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
	if m0&(uint64(1)<<18) != 0 {
		v.Cached = true
	}
	if m0&(uint64(1)<<19) != 0 {
		v.Condition = true
	}
	if m0&(uint64(1)<<20) != 0 {
		v.BasicBool = true
	}
	if m0&(uint64(1)<<21) != 0 {
		v.IsString = true
	}
	if m0&(uint64(1)<<22) != 0 {
		v.Low = true
	}
	if m0&(uint64(1)<<23) != 0 {
		v.High = true
	}
	if m0&(uint64(1)<<24) != 0 {
		v.Max = true
	}
	if m0&(uint64(1)<<25) != 0 {
		v.MakeSliceCheck = true
	}
	if m0&(uint64(1)<<26) != 0 {
		v.Heap = true
	}
	if m0&(uint64(1)<<27) != 0 {
		v.Blocking = true
	}
	if m0&(uint64(1)<<28) != 0 {
		v.IsAddr = true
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

func codec_2_bytecodeValueEncode(e *bytecodeDataEncoder, v *[2]bytecodeValue) {
	for i := range *v {
		codecbytecodeValueEncode(e, &(*v)[i])
	}
}

func codec_2_bytecodeValueDecode(d *bytecodeDataDecoder, v *[2]bytecodeValue) {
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

func codec____registerEncode(e *bytecodeDataEncoder, v *[][]register) {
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

func codec____registerDecode(d *bytecodeDataDecoder, v *[][]register) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 24) {
		d.fail("invalid slice length")
		return
	}
	*v = make([][]register, int(n))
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

func codec__bytecodeSelectStateEncode(e *bytecodeDataEncoder, v *[]bytecodeSelectState) {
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

func codec__bytecodeSelectStateDecode(d *bytecodeDataDecoder, v *[]bytecodeSelectState) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 24) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeSelectState, int(n))
	for i := range *v {
		codecbytecodeSelectStateDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeSelectStateZero(v *bytecodeSelectState) bool {
	return v.Chan == 0 && v.Send == 0 && v.Dir == 0
}

func codecbytecodeSelectStateEncode(e *bytecodeDataEncoder, v *bytecodeSelectState) {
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

func codecbytecodeSelectStateDecode(d *bytecodeDataDecoder, v *bytecodeSelectState) {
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

func codecbytecodeCallAuxZero(v *bytecodeCallAux) bool {
	return v.DeferStack == 0 && v.Kind == 0 && v.Signature == 0 && v.Target == 0 && v.Arguments == nil && v.Name == "" && v.ExtractResults == nil && codeccallRuntimeRegistersZero(&v.Runtime)
}

func codecbytecodeCallAuxEncode(e *bytecodeDataEncoder, v *bytecodeCallAux) {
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

func codecbytecodeCallAuxDecode(d *bytecodeDataDecoder, v *bytecodeCallAux) {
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

func codeccallKindEncode(e *bytecodeDataEncoder, v *callKind) {
	e.u(uint64(*v))
}

func codeccallKindDecode(d *bytecodeDataDecoder, v *callKind) {
	n := d.u()
	x := callKind(n)
	if uint64(x) != n {
		d.fail("integer overflow")
		return
	}
	*v = x
}

func codeccallRuntimeRegistersZero(v *callRuntimeRegisters) bool {
	return v.DeferStack == 0 && v.Target == 0 && v.Arguments == nil && v.ExtractResults == nil
}

func codeccallRuntimeRegistersEncode(e *bytecodeDataEncoder, v *callRuntimeRegisters) {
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

func codeccallRuntimeRegistersDecode(d *bytecodeDataDecoder, v *callRuntimeRegisters) {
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

func codecbuiltinRuntimeRegistersZero(v *builtinRuntimeRegisters) bool {
	return v.Arguments == nil && v.Result == 0 && v.Bound == false
}

func codecbuiltinRuntimeRegistersEncode(e *bytecodeDataEncoder, v *builtinRuntimeRegisters) {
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

func codecbuiltinRuntimeRegistersDecode(d *bytecodeDataDecoder, v *builtinRuntimeRegisters) {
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

func codecbytecodeDebugObjectZero(v *bytecodeDebugObject) bool {
	return v.Kind == "" && v.Name == "" && v.PackagePath == "" && v.PackageName == "" && v.Constant == "" && v.Pos == 0 && v.Type == 0
}

func codecbytecodeDebugObjectEncode(e *bytecodeDataEncoder, v *bytecodeDebugObject) {
	if !e.enter() {
		return
	}
	defer func() { e.depth-- }()
	var m0 uint64
	if !(v.Kind == "") {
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
		codecstringEncode(e, &v.Kind)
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

func codecbytecodeDebugObjectDecode(d *bytecodeDataDecoder, v *bytecodeDebugObject) {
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
		codecstringDecode(d, &v.Kind)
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

func codec___2_registerEncode(e *bytecodeDataEncoder, v *[][2]register) {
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

func codec___2_registerDecode(d *bytecodeDataDecoder, v *[][2]register) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 16) {
		d.fail("invalid slice length")
		return
	}
	*v = make([][2]register, int(n))
	for i := range *v {
		codec_2_registerDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codec_2_registerEncode(e *bytecodeDataEncoder, v *[2]register) {
	for i := range *v {
		codecregisterEncode(e, &(*v)[i])
	}
}

func codec_2_registerDecode(d *bytecodeDataDecoder, v *[2]register) {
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

func codec_bytecodeNumericInputEncode(e *bytecodeDataEncoder, v **bytecodeNumericInput) {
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

func codec_bytecodeNumericInputDecode(d *bytecodeDataDecoder, v **bytecodeNumericInput) {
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
	*v = new(bytecodeNumericInput)
	codecbytecodeNumericInputDecode(d, *v)
}

func codecbytecodeNumericInputZero(v *bytecodeNumericInput) bool {
	return v.Types == nil && v.Results == nil && v.Boundaries == nil
}

func codecbytecodeNumericInputEncode(e *bytecodeDataEncoder, v *bytecodeNumericInput) {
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

func codecbytecodeNumericInputDecode(d *bytecodeDataDecoder, v *bytecodeNumericInput) {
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

func codecmap_register_bytecodeTypeIDEncode(e *bytecodeDataEncoder, v *map[register]bytecodeTypeID) {
	if *v == nil {
		e.u(0)
		return
	}
	if !e.charge(uint64(len(*v)), 80) {
		return
	}
	e.u(uint64(len(*v)) + 1)
	keys := make([]register, 0, len(*v))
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

func codecmap_register_bytecodeTypeIDDecode(d *bytecodeDataDecoder, v *map[register]bytecodeTypeID) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off)/2 || !d.charge(n, 80) {
		d.fail("invalid map length")
		return
	}
	*v = make(map[register]bytecodeTypeID, int(n))
	for ; n > 0; n-- {
		var k register
		var x bytecodeTypeID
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

func codec__bytecodeBoundaryEncode(e *bytecodeDataEncoder, v *[]bytecodeBoundary) {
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

func codec__bytecodeBoundaryDecode(d *bytecodeDataDecoder, v *[]bytecodeBoundary) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 48) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeBoundary, int(n))
	for i := range *v {
		codecbytecodeBoundaryDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeBoundaryZero(v *bytecodeBoundary) bool { return v.Reads == nil && v.Writes == nil }

func codecbytecodeBoundaryEncode(e *bytecodeDataEncoder, v *bytecodeBoundary) {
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

func codecbytecodeBoundaryDecode(d *bytecodeDataDecoder, v *bytecodeBoundary) {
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

func codec__bytecodeGlobalEncode(e *bytecodeDataEncoder, v *[]bytecodeGlobal) {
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
		codecbytecodeGlobalEncode(e, &(*v)[i])
	}
}

func codec__bytecodeGlobalDecode(d *bytecodeDataDecoder, v *[]bytecodeGlobal) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 48) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeGlobal, int(n))
	for i := range *v {
		codecbytecodeGlobalDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeGlobalZero(v *bytecodeGlobal) bool {
	return v.Name == "" && v.Type == 0 && v.Alias == "" && v.External == false
}

func codecbytecodeGlobalEncode(e *bytecodeDataEncoder, v *bytecodeGlobal) {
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
}

func codecbytecodeGlobalDecode(d *bytecodeDataDecoder, v *bytecodeGlobal) {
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
		codecbytecodeTypeIDDecode(d, &v.Type)
	}
	if m0&(uint64(1)<<2) != 0 {
		codecstringDecode(d, &v.Alias)
	}
	if m0&(uint64(1)<<3) != 0 {
		v.External = true
	}
}

func codec__bytecodeMethodEncode(e *bytecodeDataEncoder, v *[]bytecodeMethod) {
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

func codec__bytecodeMethodDecode(d *bytecodeDataDecoder, v *[]bytecodeMethod) {
	n := d.u()
	if d.err != nil || n == 0 {
		return
	}
	n--
	if n > uint64(len(d.data)-d.off) || !d.charge(n, 32) {
		d.fail("invalid slice length")
		return
	}
	*v = make([]bytecodeMethod, int(n))
	for i := range *v {
		codecbytecodeMethodDecode(d, &(*v)[i])
		if d.err != nil {
			return
		}
	}
}

func codecbytecodeMethodZero(v *bytecodeMethod) bool {
	return v.Type == 0 && v.Name == "" && v.Function == 0
}

func codecbytecodeMethodEncode(e *bytecodeDataEncoder, v *bytecodeMethod) {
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

func codecbytecodeMethodDecode(d *bytecodeDataDecoder, v *bytecodeMethod) {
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

func codecPackedAuxZero(p bytecodePackedAux) bool { a := p.expand(); return codecbytecodeAuxZero(&a) }
func codecPackedAuxEncode(e *bytecodeDataEncoder, p bytecodePackedAux) {
	a := p.expand()
	codecbytecodeAuxEncode(e, &a)
}
func codecPackedAuxDecode(d *bytecodeDataDecoder, p *bytecodePackedAux) {
	if !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	start, budget := d.off, d.budget
	m0 := d.u()
	if m0>>61 != 0 {
		d.fail("unknown field")
		return
	}
	var kind string
	if m0&1 != 0 {
		codecstringDecode(d, &kind)
	}
	if d.err != nil {
		return
	}
	switch kind {
	case "binaryOpAux":
		if m0 & ^uint64(49167) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedBinary)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "unaryOpAux":
		if m0 & ^uint64(245767) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedUnary)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "phiAux":
		if m0 & ^uint64(258234908673) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedPhi)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "jumpAux":
		if m0 & ^uint64(8589934593) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedJump)
		if m0&(uint64(1)<<33) != 0 {
			codecint32Decode(d, &v.JumpTarget)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "ifAux":
		if m0 & ^uint64(4296556545) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedIf)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "returnAux":
		if m0 & ^uint64(35433480193) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedReturn)
		if m0&(uint64(1)<<30) != 0 {
			codecintDecode(d, &v.Results)
		}
		if m0&(uint64(1)<<35) != 0 {
			codec__registerDecode(d, &v.RuntimeResults)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "extractAux":
		if m0 & ^uint64(2147483649) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedExtract)
		if m0&(uint64(1)<<31) != 0 {
			codecintDecode(d, &v.Index)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "nextAux":
		if m0 & ^uint64(2097153) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedNext)
		if m0&(uint64(1)<<21) != 0 {
			v.IsString = true
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "fieldAux":
		if m0 & ^uint64(282301758177553) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedField)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "lookupAux":
		if m0 & ^uint64(1649267507409) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedLookup)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "indexAux":
		if m0 & ^uint64(2748779069489) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedIndex)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "sliceAux":
		if m0 & ^uint64(31336144306225) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedSlice)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<5) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Target)
		}
		if m0&(uint64(1)<<22) != 0 {
			v.Low = true
		}
		if m0&(uint64(1)<<23) != 0 {
			v.High = true
		}
		if m0&(uint64(1)<<24) != 0 {
			v.Max = true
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
		*p = bytecodePackedAux{kind, v}
		return
	case "rangeAux":
		if m0 & ^uint64(209) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedRange)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<6) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Key)
		}
		if m0&(uint64(1)<<7) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Element)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "typeAssertAux":
		if m0 & ^uint64(549755887665) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedAssert)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "conversionAux":
		if m0 & ^uint64(549755813937) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedConversion)
		if m0&(uint64(1)<<4) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Source)
		}
		if m0&(uint64(1)<<5) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Target)
		}
		if m0&(uint64(1)<<39) != 0 {
			codecregisterDecode(d, &v.RuntimeSource)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "creationAux":
		if m0 & ^uint64(67108897) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedCreation)
		if m0&(uint64(1)<<5) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Target)
		}
		if m0&(uint64(1)<<26) != 0 {
			v.Heap = true
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "sendAux":
		if m0 & ^uint64(105553116267013) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedSend)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "storeAux":
		if m0 & ^uint64(211106232534021) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedStore)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "mapUpdateAux":
		if m0 & ^uint64(2117) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedMap)
		if m0&(uint64(1)<<2) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Type)
		}
		if m0&(uint64(1)<<6) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Key)
		}
		if m0&(uint64(1)<<11) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Map)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "panicAux":
		if m0 & ^uint64(70368744177669) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedPanic)
		if m0&(uint64(1)<<2) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Type)
		}
		if m0&(uint64(1)<<46) != 0 {
			codecregisterDecode(d, &v.RuntimeValue)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "closureAux":
		if m0 & ^uint64(1125917086715905) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedClosure)
		if m0&(uint64(1)<<12) != 0 {
			codecbytecodeTypeIDDecode(d, &v.Signature)
		}
		if m0&(uint64(1)<<34) != 0 {
			codec__registerDecode(d, &v.Registers)
		}
		if m0&(uint64(1)<<50) != 0 {
			codecuint32Decode(d, &v.Body)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "callSiteAux", "callAux", "directCallAux", "externalCallAux", "dynamicCallAux", "closureCallAux", "invokeCallAux", "builtinCallAux", "bodyCallAux":
		if m0 & ^uint64(287104493424738305) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedCall)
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
		*p = bytecodePackedAux{kind, v}
		return
	case "selectAux":
		if m0 & ^uint64(562950087639041) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedSelect)
		if m0&(uint64(1)<<27) != 0 {
			v.Blocking = true
		}
		if m0&(uint64(1)<<49) != 0 {
			codec__bytecodeSelectStateDecode(d, &v.States)
		}
		*p = bytecodePackedAux{kind, v}
		return
	case "instructionDebugRefAux":
		if m0 & ^uint64(2017612633330417665) != 0 {
			break
		}
		if !d.charge(1, 1064) {
			return
		}
		v := bytecodeAuxSlot(&d.bytecodePackedDebug)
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
		*p = bytecodePackedAux{kind, v}
		return
	}
	// Replay the legacy path with exactly its original resource accounting.
	d.off, d.budget = start, budget
	d.depth--
	d.nodes--
	var a bytecodeAux
	codecbytecodeAuxDecode(d, &a)
	d.depth++
	if d.err == nil && d.charge(1, 1064) {
		*p = packBytecodeAux(a)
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
