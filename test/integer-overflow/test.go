package main

// --- OVERFLOW / UNDERFLOW CASES (NON-COMPLIANT) ---

// Addition overflow on int8 with constant-initialized operands
func testAddOverflowInt8() {
	var a int8 = 100
	var b int8 = 100
	_ = a + b // $ hasResult: 100 + 100 = 200 > 127
}

// Subtraction underflow on int8
func testSubUnderflowInt8() {
	var a int8 = -100
	var b int8 = 100
	_ = a - b // $ hasResult: -100 - 100 = -200 < -128
}

// Multiplication overflow on int8 with constant multiplier
func testMulOverflowInt8() {
	var a int8 = 50
	_ = a * 3 // $ hasResult: 50 * 3 = 150 > 127
}

// Parameter addition overflow – full int8 range
func testParamAddOverflow(a int8, b int8) int8 {
	return a + b // $ hasResult: 127 + 127 = 254 > 127
}

// Parameter subtraction overflow – full int8 range
func testParamSubOverflow(a int8, b int8) int8 {
	return a - b // $ hasResult: 127 - (-128) = 255 > 127
}

// Unsigned subtraction underflow
func testUnsignedSubUnderflow() {
	var a uint8 = 5
	var b uint8 = 10
	_ = a - b // $ hasResult: 5 - 10 = -5 < 0
}

// Unary negation overflow (negating MinInt8)
func testNegationOverflow() {
	var a int8 = -128
	_ = -a // $ hasResult: -(-128) = 128 > 127
}

// Use of variable after increment past max
func testIncrementOverflowUse() {
	var a int8 = 127
	a++
	_ = a // $ hasResult: 127 + 1 = 128 > 127
}

// Use of variable after compound-assignment overflow
func testCompoundAssignOverflowUse() {
	var a int8 = 100
	a += 100
	_ = a // $ hasResult: 100 + 100 = 200 > 127
}

// Multiplication overflow with negative constant
func testMulUnderflowInt8() {
	var a int8 = 50
	_ = a * -3 // $ hasResult: 50 * -3 = -150 < -128
}

// Addition overflow on uint16
func testAddOverflowUint16() {
	var a uint16 = 60000
	var b uint16 = 10000
	_ = a + b // $ hasResult: 60000 + 10000 = 70000 > 65535
}

// --- SAFE CASES (COMPLIANT) ---

// Addition within range
func testSafeAddInt8() {
	var a int8 = 10
	var b int8 = 20
	_ = a + b // safe: 10 + 20 = 30 ≤ 127
}

// Multiplication within range
func testSafeMulInt8() {
	var a int8 = 10
	_ = a * 2 // safe: 10 * 2 = 20 ≤ 127
}

// Safe unsigned subtraction
func testSafeUnsignedSub() {
	var a uint8 = 20
	var b uint8 = 10
	_ = a - b // safe: 20 - 10 = 10 ≥ 0
}

// Guarded addition (condition limits the upper bound)
func testGuardedAddSafe(a int8) {
	if a <= 100 {
		_ = a + 20 // safe: a ≤ 100, so a + 20 ≤ 120 ≤ 127
	}
}

// Bitwise-AND limits the range
func testBitwiseAndSafe(a int8) {
	b := a & 0x0F  // masks to 0-15
	_ = b + 100    // safe: max 15 + 100 = 115 ≤ 127
}

// Safe negation
func testSafeNegation() {
	var a int8 = 100
	_ = -a // safe: -(100) = -100 ≥ -128
}

// Safe decrement
func testSafeDecrement() {
	var a int8 = -120
	a--
	_ = a // safe: -120 - 1 = -121 ≥ -128
}

func main() {}
