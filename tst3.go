//
// ternary search tree
//

package tst

type key3_t struct {
	prev uint64
	next uint64
	pos  int
}

type Mapped_t[Value_t any] struct {
	value Value_t
}

type Tree3_t[Value_t any] struct {
	root map[key3_t]*Mapped_t[Value_t]
}

func NewTree3[Value_t any]() *Tree3_t[Value_t] {
	return &Tree3_t[Value_t]{
		root: map[key3_t]*Mapped_t[Value_t]{},
	}
}

func (self *Tree3_t[Value_t]) Add(prefix string, value Value_t) (mapped *Mapped_t[Value_t], ok bool) {
	var code byte
	key := key3_t{}
	state := State256_t{}
	state.Reset()
	for key.pos, code = range []byte(prefix) {
		key.prev = state.Sum64()
		key.next = state.StateAdd(code)
		if mapped, ok = self.root[key]; !ok {
			self.root[key] = nil
		}
	}
	if mapped == nil {
		mapped = &Mapped_t[Value_t]{value: value}
		self.root[key] = mapped
		ok = true
	}
	return
}

func (self *Tree3_t[Value_t]) Search(in string) (value Value_t, length int, found int) {
	var ok bool
	var code byte
	var temp *Mapped_t[Value_t]
	key := key3_t{}
	state := State256_t{}
	state.Reset()
	for length, code = range []byte(in) {
		key.pos = length
		key.prev = state.Sum64()
		key.next = state.StateAdd(code)
		if temp, ok = self.root[key]; !ok {
			return
		}
		if temp != nil {
			found++
			value = temp.value
		}
	}
	return
}

type State256_t struct {
	a, b, e uint64
}

func (self *State256_t) Reset() {
	self.e = 0b10010000_01001000_00100100_00010010_10001000_01000100_00100010_00010001
}

func (self *State256_t) Sum64() uint64 {
	return self.e
}

// 1000: 0
func (self *State256_t) StateAdd(c byte) uint64 {
	self.e = self.e ^ uint64(c)
	_, C := CellBC05(63, self.e)
	self.e = ROL64N(self.e*C, 1)
	return self.e
}

func (self *State256_t) StateAdd01(c byte) uint64 {
	self.e = self.e ^ uint64(c)
	_, C := CellBC05(56, self.e)
	self.e = self.e * C
	// close channel
	self.e = self.e ^ (self.e >> 48)
	return self.e
}

// 0 0 -> 255
// shift = [1,63]
// [1,32]  c = (1 − t)
// [33,48] c = (1 − t) * (1 + t^2)
// [49,56] c = (1 − t) * (1 + t^2) * (1 + t^4)
// [57,60] c = (1 − t) * (1 + t^2) * (1 + t^4) * (1 + t^8)
// [61,62] c = (1 − t) * (1 + t^2) * (1 + t^4) * (1 + t^8) * (1 + t^16)
// [63]    c = (1 − t) * (1 + t^2) * (1 + t^4) * (1 + t^8) * (1 + t^16) * (1 + t^32)
func CellBC05(shift, pos uint64) (b, c uint64) {
	m := 64 - shift
	t := pos << m
	b = t + 1
	c = 1 - t
	for m < 32 {
		t = t * t
		c = c * (1 + t)
		m = m << 1
	}
	return
}

func CellBC04(shift, pos uint64) (b, c uint64) {
	b = 1 + pos<<(64-shift) //
	c = 2 - b               // 2
	c *= 2 - b*c            // 4
	c *= 2 - b*c            // 8
	c *= 2 - b*c            // 16
	c *= 2 - b*c            // 32
	c *= 2 - b*c            // 64
	return
}

// 0 0 -> 255
// shift_max = 32
func CellBC03(shift, pos uint64) (b uint64, c uint64) {
	b = (pos)<<(64-shift) + 1
	c = (0xFFFF_FFFF_FFFF_FFFF-pos+1)<<(64-shift) + 1
	return
}

// 0 1 -> 256
// shift_max = 32
func CellBC02(shift, pos uint64) (b uint64, c uint64) {
	b = (pos+1)<<(64-shift) + 1
	c = (0xFFFF_FFFF_FFFF_FFFF-pos)<<(64-shift) + 1
	return
}

// 0 256 -> 1
// shift_max = 32
func CellBC01(shift, pos uint64) (b uint64, c uint64) {
	b = (256-pos)<<(64-shift) + 1
	c = (0xFFFF_FFFF_FFFF_FF00+pos)<<(64-shift) + 1
	return
}

// a * InvUint64(a) = 1
// только для нечётных чисел
// обратный элемент к a по модулю 2^64 методом Ньютона
func InvUint64(a uint64) (x uint64) {
	x = 1
	x *= 2 - a*x
	x *= 2 - a*x
	x *= 2 - a*x
	x *= 2 - a*x
	x *= 2 - a*x
	x *= 2 - a*x
	return
}

// n = [0,63]
func ROL64N(in, n uint64) uint64 {
	if n > 0 {
		return (in << n) | (in >> (64 - n))
	}
	return in
}

// n = [0,63]
func ROR64N(in, n uint64) uint64 {
	if n > 0 {
		return (in >> n) | (in << (64 - n))
	}
	return in
}

func Forward(size uint64, current uint64, offset uint64) uint64 {
	return (size + current + offset%size) % size
}

func Backward(size uint64, current uint64, offset uint64) uint64 {
	return (size + current - offset%size) % size
}

func Mul_u64(a uint64, b uint64) (hi uint64, lo uint64) {
	a_hi, a_lo := a>>32, a&0xFFFFFFFF
	b_hi, b_lo := b>>32, b&0xFFFFFFFF

	lo = a_lo * b_lo
	mid := a_hi*b_lo + a_lo*b_hi + (lo >> 32)

	hi = a_hi*b_hi + (mid >> 32)
	lo = (mid << 32) | (lo & 0xFFFFFFFF)

	return
}

// Little Endian: 0x12345678 <-> []{0x78, 0x56, 0x34, 0x12}
// Big Endian:    0x12345678 <-> []{0x12, 0x34, 0x56, 0x78}
