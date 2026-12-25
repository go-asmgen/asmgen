package arm64

var neonIntGolden = []struct {
	op   string
	regs []int
	want uint32
}{
	{"urhadd8b", []int{0, 0, 0}, 0x2e201400},    // urhadd v0.8b, v0.8b, v0.8b
	{"urhadd8b", []int{3, 2, 1}, 0x2e211443},    // urhadd v3.8b, v2.8b, v1.8b
	{"urhadd8b", []int{31, 0, 0}, 0x2e20141f},   // urhadd v31.8b, v0.8b, v0.8b
	{"urhadd8b", []int{0, 31, 0}, 0x2e2017e0},   // urhadd v0.8b, v31.8b, v0.8b
	{"urhadd8b", []int{0, 0, 31}, 0x2e3f1400},   // urhadd v0.8b, v0.8b, v31.8b
	{"urhadd8b", []int{17, 9, 26}, 0x2e3a1531},  // urhadd v17.8b, v9.8b, v26.8b
	{"urhadd8b", []int{31, 31, 31}, 0x2e3f17ff}, // urhadd v31.8b, v31.8b, v31.8b
	{"umull8h", []int{0, 0, 0}, 0x2e20c000},     // umull v0.8h, v0.8b, v0.8b
	{"umull8h", []int{3, 2, 1}, 0x2e21c043},     // umull v3.8h, v2.8b, v1.8b
	{"umull8h", []int{31, 0, 0}, 0x2e20c01f},    // umull v31.8h, v0.8b, v0.8b
	{"umull8h", []int{0, 31, 0}, 0x2e20c3e0},    // umull v0.8h, v31.8b, v0.8b
	{"umull8h", []int{0, 0, 31}, 0x2e3fc000},    // umull v0.8h, v0.8b, v31.8b
	{"umull8h", []int{17, 9, 26}, 0x2e3ac131},   // umull v17.8h, v9.8b, v26.8b
	{"umull8h", []int{31, 31, 31}, 0x2e3fc3ff},  // umull v31.8h, v31.8b, v31.8b
	{"umlal8h", []int{0, 0, 0}, 0x2e208000},     // umlal v0.8h, v0.8b, v0.8b
	{"umlal8h", []int{3, 2, 1}, 0x2e218043},     // umlal v3.8h, v2.8b, v1.8b
	{"umlal8h", []int{31, 0, 0}, 0x2e20801f},    // umlal v31.8h, v0.8b, v0.8b
	{"umlal8h", []int{0, 31, 0}, 0x2e2083e0},    // umlal v0.8h, v31.8b, v0.8b
	{"umlal8h", []int{0, 0, 31}, 0x2e3f8000},    // umlal v0.8h, v0.8b, v31.8b
	{"umlal8h", []int{17, 9, 26}, 0x2e3a8131},   // umlal v17.8h, v9.8b, v26.8b
	{"umlal8h", []int{31, 31, 31}, 0x2e3f83ff},  // umlal v31.8h, v31.8b, v31.8b
	{"mul8h", []int{0, 0, 0}, 0x4e609c00},       // mul v0.8h, v0.8h, v0.8h
	{"mul8h", []int{3, 2, 1}, 0x4e619c43},       // mul v3.8h, v2.8h, v1.8h
	{"mul8h", []int{31, 0, 0}, 0x4e609c1f},      // mul v31.8h, v0.8h, v0.8h
	{"mul8h", []int{0, 31, 0}, 0x4e609fe0},      // mul v0.8h, v31.8h, v0.8h
	{"mul8h", []int{0, 0, 31}, 0x4e7f9c00},      // mul v0.8h, v0.8h, v31.8h
	{"mul8h", []int{17, 9, 26}, 0x4e7a9d31},     // mul v17.8h, v9.8h, v26.8h
	{"mul8h", []int{31, 31, 31}, 0x4e7f9fff},    // mul v31.8h, v31.8h, v31.8h
	{"mla8h", []int{0, 0, 0}, 0x4e609400},       // mla v0.8h, v0.8h, v0.8h
	{"mla8h", []int{3, 2, 1}, 0x4e619443},       // mla v3.8h, v2.8h, v1.8h
	{"mla8h", []int{31, 0, 0}, 0x4e60941f},      // mla v31.8h, v0.8h, v0.8h
	{"mla8h", []int{0, 31, 0}, 0x4e6097e0},      // mla v0.8h, v31.8h, v0.8h
	{"mla8h", []int{0, 0, 31}, 0x4e7f9400},      // mla v0.8h, v0.8h, v31.8h
	{"mla8h", []int{17, 9, 26}, 0x4e7a9531},     // mla v17.8h, v9.8h, v26.8h
	{"mla8h", []int{31, 31, 31}, 0x4e7f97ff},    // mla v31.8h, v31.8h, v31.8h
	{"orr16b", []int{0, 0, 0}, 0x4ea01c00},      // orr v0.16b, v0.16b, v0.16b
	{"orr16b", []int{3, 2, 1}, 0x4ea11c43},      // orr v3.16b, v2.16b, v1.16b
	{"orr16b", []int{31, 0, 0}, 0x4ea01c1f},     // orr v31.16b, v0.16b, v0.16b
	{"orr16b", []int{0, 31, 0}, 0x4ea01fe0},     // orr v0.16b, v31.16b, v0.16b
	{"orr16b", []int{0, 0, 31}, 0x4ebf1c00},     // orr v0.16b, v0.16b, v31.16b
	{"orr16b", []int{17, 9, 26}, 0x4eba1d31},    // orr v17.16b, v9.16b, v26.16b
	{"orr16b", []int{31, 31, 31}, 0x4ebf1fff},   // orr v31.16b, v31.16b, v31.16b
	{"srshr8h", []int{0, 0, 1}, 0x4f1f2400},     // srshr v0.8h, v0.8h, #1
	{"srshr8h", []int{3, 2, 6}, 0x4f1a2443},     // srshr v3.8h, v2.8h, #6
	{"srshr8h", []int{31, 0, 8}, 0x4f18241f},    // srshr v31.8h, v0.8h, #8
	{"srshr8h", []int{0, 31, 16}, 0x4f1027e0},   // srshr v0.8h, v31.8h, #16
	{"srshr8h", []int{17, 9, 15}, 0x4f112531},   // srshr v17.8h, v9.8h, #15
	{"xtn8b", []int{0, 0}, 0x0e212800},          // xtn v0.8b, v0.8h
	{"xtn8b", []int{3, 2}, 0x0e212843},          // xtn v3.8b, v2.8h
	{"xtn8b", []int{31, 0}, 0x0e21281f},         // xtn v31.8b, v0.8h
	{"xtn8b", []int{0, 31}, 0x0e212be0},         // xtn v0.8b, v31.8h
	{"xtn8b", []int{17, 9}, 0x0e212931},         // xtn v17.8b, v9.8h
	{"dup8b", []int{0, 0}, 0x0e010c00},          // dup v0.8b, w0
	{"dup8h", []int{0, 0}, 0x4e020c00},          // dup v0.8h, w0
	{"ld1", []int{0, 0}, 0x0c407000},            // ld1 {v0.8b}, [x0]
	{"st1", []int{0, 0}, 0x0c007000},            // st1 {v0.8b}, [x0]
	{"dup8b", []int{31, 1}, 0x0e010c3f},         // dup v31.8b, w1
	{"dup8h", []int{31, 1}, 0x4e020c3f},         // dup v31.8h, w1
	{"ld1", []int{31, 1}, 0x0c40703f},           // ld1 {v31.8b}, [x1]
	{"st1", []int{31, 1}, 0x0c00703f},           // st1 {v31.8b}, [x1]
	{"dup8b", []int{20, 12}, 0x0e010d94},        // dup v20.8b, w12
	{"dup8h", []int{20, 12}, 0x4e020d94},        // dup v20.8h, w12
	{"ld1", []int{20, 12}, 0x0c407194},          // ld1 {v20.8b}, [x12]
	{"st1", []int{20, 12}, 0x0c007194},          // st1 {v20.8b}, [x12]
	{"dup8b", []int{5, 30}, 0x0e010fc5},         // dup v5.8b, w30
	{"dup8h", []int{5, 30}, 0x4e020fc5},         // dup v5.8h, w30
	{"ld1", []int{5, 30}, 0x0c4073c5},           // ld1 {v5.8b}, [x30]
	{"st1", []int{5, 30}, 0x0c0073c5},           // st1 {v5.8b}, [x30]
	{"inss", []int{0, 0, 0}, 0x4e041c00},        // mov v0.s[0], w0
	{"exts", []int{0, 0, 0}, 0x0e043c00},        // mov w0, v0.s[0]
	{"inss", []int{1, 3, 7}, 0x4e1c1ce1},        // mov v1.s[3], w7
	{"exts", []int{1, 3, 7}, 0x0e1c3c27},        // mov w7, v1.s[3]
	{"inss", []int{31, 1, 30}, 0x4e0c1fdf},      // mov v31.s[1], w30
	{"exts", []int{31, 1, 30}, 0x0e0c3ffe},      // mov w30, v31.s[1]
	{"inss", []int{5, 2, 12}, 0x4e141d85},       // mov v5.s[2], w12
	{"exts", []int{5, 2, 12}, 0x0e143cac},       // mov w12, v5.s[2]
	{"insh", []int{0, 0, 0}, 0x4e021c00},        // mov v0.h[0], w0
	{"exth", []int{0, 0, 0}, 0x0e023c00},        // umov w0, v0.h[0]
	{"insh", []int{1, 7, 7}, 0x4e1e1ce1},        // mov v1.h[7], w7
	{"exth", []int{1, 7, 7}, 0x0e1e3c27},        // umov w7, v1.h[7]
	{"insh", []int{31, 5, 30}, 0x4e161fdf},      // mov v31.h[5], w30
	{"exth", []int{31, 5, 30}, 0x0e163ffe},      // umov w30, v31.h[5]
	{"insh", []int{5, 2, 12}, 0x4e0a1d85},       // mov v5.h[2], w12
	{"exth", []int{5, 2, 12}, 0x0e0a3cac},       // umov w12, v5.h[2]
}
