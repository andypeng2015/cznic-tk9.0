// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tk9_0 // import "modernc.org/tk9.0"

import _ "embed"

const (
	tclBin = "libtcl9.0.dylib"
	tkBin  = "libtcl9tk9.0.dylib"
)

var moreDLLs = []*dllInfo{
	{"libtcl9tkimg2.0.1.dylib", "Tkimg_Init"},
	{"libtcl9jpegtcl9.6.0.dylib", "Jpegtcl_Init"},
	{"libtcl9tkimgjpeg2.0.1.dylib", "Tkimgjpeg_Init"},
	{"libtcl9tkimgbmp2.0.1.dylib", "Tkimgbmp_Init"},
	{"libtcl9tkimgico2.0.1.dylib", "Tkimgico_Init"},
	{"libtcl9tkimgpcx2.0.1.dylib", "Tkimgpcx_Init"},
	{"libtcl9tkimgxpm2.0.1.dylib", "Tkimgxpm_Init"},
	{"libtcl9zlibtcl1.3.1.dylib", "Zlibtcl_Init"},
	{"libtcl9pngtcl1.6.44.dylib", "Pngtcl_Init"},
	{"libtcl9tkimgpng2.0.1.dylib", "Tkimgpng_Init"},
	{"libtcl9tkimgppm2.0.1.dylib", "Tkimgppm_Init"},
	{"libtcl9tkimgtga2.0.1.dylib", "Tkimgtga_Init"},
	{"libtcl9tifftcl4.7.0.dylib", "Tifftcl_Init"},
	{"libtcl9tkimgtiff2.0.1.dylib", "Tkimgtiff_Init"},
	{"libtcl9tkimgxbm2.0.1.dylib", "Tkimgxbm_Init"},
}

//go:embed embed/darwin/arm64/lib.zip
var libZip []byte

//go:embed embed/darwin/arm64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.dylib":               "92c30950b64764e05f52eb436c3a3aa2b324915de5769c19416b63ff1e0ed824",
	"libtcl9jpegtcl9.6.0.dylib":     "e09bd339d1080be4ed3ede6bb6c3b389d528d3e16bb188499eddaccb63d37bd1",
	"libtcl9pngtcl1.6.44.dylib":     "4ded1f12c66e7d49a8d6451cefe5b410353a681114bedb80df079adae17749c7",
	"libtcl9tifftcl4.7.0.dylib":     "3022d7d4f9a6ee9f5dfaf82e4ea8177346aa5ec692a0d436060f7de3de96977a",
	"libtcl9tk9.0.dylib":            "86f279ae5791532edb18eac4e63891c4ceca8eb208686e8ddeaaa54e8ef8dc56",
	"libtcl9tkimg2.0.1.dylib":       "a69c90c74d533987ba9e06e70164d875f3b6ed3b8086266e2ff4aa5cc1fac838",
	"libtcl9tkimgbmp2.0.1.dylib":    "84d93e2d69c81e27abba9a53f3d05562a4eaa7c97048f2b04b7a4013062f6fe8",
	"libtcl9tkimgdted2.0.1.dylib":   "36c6b21890e3ef16723a4514394cd956727c89a05be8d39d90a077e546b199f9",
	"libtcl9tkimgflir2.0.1.dylib":   "d106e05ccac9cef8bc2fd7089185638f94896f6519dba2045c0010e3a64b2fbf",
	"libtcl9tkimggif2.0.1.dylib":    "d64515f843efa8d1af77465dd98862863d51da403a5551dbd7f7efc1164bf495",
	"libtcl9tkimgico2.0.1.dylib":    "f80126fc074b19a10c3bd91d60253875e6aefbe6aec407c978b9a6655f857826",
	"libtcl9tkimgjpeg2.0.1.dylib":   "e1c71ebe07e086d95bc01f985fed89a12e95cea087f5e80bfc9e1ced70ffa491",
	"libtcl9tkimgpcx2.0.1.dylib":    "b60f49c6134cefdc87dea8da03466f28dfb5a8cb5695a9febf8074abe3b7d9c7",
	"libtcl9tkimgpixmap2.0.1.dylib": "bcb06b7a329819739687434febecb9226eebb7155be49a2e28755c93b7fb8a52",
	"libtcl9tkimgpng2.0.1.dylib":    "2a88746f09454fd3fc9b4ae37c76ddd155504476434f577b797e6c85ed429ead",
	"libtcl9tkimgppm2.0.1.dylib":    "1611a832ddbc9f1f63f0814b8d01a83ad0a7c8e3e738cb84c7c6d2d00fabedff",
	"libtcl9tkimgps2.0.1.dylib":     "de5dca0be64b98538618c66985ad1ea03ce3903c511fc5c3b41e59e782fdec83",
	"libtcl9tkimgraw2.0.1.dylib":    "0e459dd14e0bfb85105d0e325546cbad8fa9b33f7d76eb3f603926f3fc9eb252",
	"libtcl9tkimgsgi2.0.1.dylib":    "2159363135b6b6cd281df107a167074141ff31d9819678e53d610beeb27375bb",
	"libtcl9tkimgsun2.0.1.dylib":    "c2c4d7e00795e0b7962d1f518a74ea652244d6e9711835e7ee9eb3207e4d8bff",
	"libtcl9tkimgtga2.0.1.dylib":    "3082bda18ce8be29f163db1b97cf2a9424dade09797c5f700fa90d3609fd40f0",
	"libtcl9tkimgtiff2.0.1.dylib":   "531186e160e4903eed1d24d139d8a0936b15c3a00e242b1f77f9b7b507127447",
	"libtcl9tkimgwindow2.0.1.dylib": "d9973c9d4df47b437dbe5fd5051170e0acff70cea56835bc04239bacb3fa770d",
	"libtcl9tkimgxbm2.0.1.dylib":    "f44e6befb46073547410cb47dfe8f4a7f1a81cdb65b5c45abf3ac1f86f102332",
	"libtcl9tkimgxpm2.0.1.dylib":    "fcc2fbf87173f870282de9fe170609e5fe44fb8298cc2e8b132d89fc82c3efee",
	"libtcl9zlibtcl1.3.1.dylib":     "089e85361522e974423dc571a540e716eaf0adaa8ad1908a762c01971c1f1262",
	"libtk9.0.3.zip":                "867fb35e053e0d50c757ff27a18b7fa15db767b16ee57c08541fe777b6abd61e",
}
