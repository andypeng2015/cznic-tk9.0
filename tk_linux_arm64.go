// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tk9_0 // import "modernc.org/tk9.0"

import _ "embed"

const (
	tclBin = "libtcl9.0.so"
	tkBin  = "libtcl9tk9.0.so"
)

var moreDLLs = []*dllInfo{
	{"libtcl9tkimg2.0.1.so", "Tkimg_Init"},
	{"libtcl9jpegtcl9.6.0.so", "Jpegtcl_Init"},
	{"libtcl9tkimgjpeg2.0.1.so", "Tkimgjpeg_Init"},
	{"libtcl9tkimgbmp2.0.1.so", "Tkimgbmp_Init"},
	{"libtcl9tkimgico2.0.1.so", "Tkimgico_Init"},
	{"libtcl9tkimgpcx2.0.1.so", "Tkimgpcx_Init"},
	{"libtcl9tkimgxpm2.0.1.so", "Tkimgxpm_Init"},
	{"libtcl9zlibtcl1.3.1.so", "Zlibtcl_Init"},
	{"libtcl9pngtcl1.6.44.so", "Pngtcl_Init"},
	{"libtcl9tkimgpng2.0.1.so", "Tkimgpng_Init"},
	{"libtcl9tkimgppm2.0.1.so", "Tkimgppm_Init"},
	{"libtcl9tkimgtga2.0.1.so", "Tkimgtga_Init"},
	{"libtcl9tifftcl4.7.0.so", "Tifftcl_Init"},
	{"libtcl9tkimgtiff2.0.1.so", "Tkimgtiff_Init"},
	{"libtcl9tkimgxbm2.0.1.so", "Tkimgxbm_Init"},
}

//go:embed embed/linux/arm64/lib.zip
var libZip []byte

//go:embed embed/linux/arm64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.so":               "c9062d73ad666b8274ab2d647c5636a6abfcc93cee6bfe455c86233d7e476ef8",
	"libtcl9jpegtcl9.6.0.so":     "5c376d6f58891df97554aa1490b6ae64e16c9e0d59f9032cfd200b27911e4fb1",
	"libtcl9pngtcl1.6.44.so":     "a173a3a6b487144a8e0635c82abab5cdb31a8764b4e01efb1c74ff43add3e01a",
	"libtcl9tifftcl4.7.0.so":     "93ede6dfff7bc7168b33bf6b18fab3b283e9fee1b277f1d91a7b64559726d8c5",
	"libtcl9tk9.0.so":            "6a87495138e7429f5aaf26807af45e8cb5e3bc120375f5957272de3e947030fe",
	"libtcl9tkimg2.0.1.so":       "25b9c6bc516e018804d475cf5981eeb16e73b50809c02458e84531f8ea4a2428",
	"libtcl9tkimgbmp2.0.1.so":    "b81e90d03fe7611b866689f2d91b4e3d7aa177e9b16f51b61d539b2482b7a359",
	"libtcl9tkimgdted2.0.1.so":   "06fdcb4c61d9e2cda9d0abdefda5c4669fb3b7fa73fa8ddf8a835f5e69dd7835",
	"libtcl9tkimgflir2.0.1.so":   "0d91e24d74012340bf4907801e51e9812024018f6007cff1a8457cda32bd0eaf",
	"libtcl9tkimggif2.0.1.so":    "f6fc3255dda9e122bad60cb4b065a1f9e159e8ada966d5f987bc768a6d6fb0a9",
	"libtcl9tkimgico2.0.1.so":    "b159f17517eba9d63adccf575e3fda473738e19ef8283446c656b17b1f6274b5",
	"libtcl9tkimgjpeg2.0.1.so":   "5f514d914183d3c963cd2a6df46827a1438c13253d1b03daa916028fd1a90af0",
	"libtcl9tkimgpcx2.0.1.so":    "05958a27d3cc5b313d32fc0d3e2c1b801fa983f469bcef0ad56943c7dcfb1c0a",
	"libtcl9tkimgpixmap2.0.1.so": "cd19cd31a8a2f845a49908b3d56fe157a3b71eeaf38e1070752d5467abfb5d6b",
	"libtcl9tkimgpng2.0.1.so":    "c1275e5bb5d7305893658bdf9c31bfdf78604b5bef0540b6f3bdce931c4d8d07",
	"libtcl9tkimgppm2.0.1.so":    "6c9ab426124482e1044e1c3dae8d1ffb130d233b3619d105b389853a4e4fc7b6",
	"libtcl9tkimgps2.0.1.so":     "2ff2ebb7b68f21a98cb5191f32e1eb27c95c45e284dc61ed5bc0173af32671d9",
	"libtcl9tkimgraw2.0.1.so":    "c29030b81e923b27ca5990891abadb3f19f99abcf5f154150f8210c7e63d81e9",
	"libtcl9tkimgsgi2.0.1.so":    "f8f982446191ad1ea1a9e28790c5bb774688808c474fe5ba4bac6a48f14aad93",
	"libtcl9tkimgsun2.0.1.so":    "a2bedad86c0c3108412657cd889fdbd9549b7ee713d9e4e9f840ef122f076032",
	"libtcl9tkimgtga2.0.1.so":    "8ffb0b9be264eeff4329cba6f3d4d873a6de4df3e689c5a021cf601b413662f4",
	"libtcl9tkimgtiff2.0.1.so":   "07d4a0bc011352f4dcfa4e94bbf41d890960410dab8d14c58d3834348678e0db",
	"libtcl9tkimgwindow2.0.1.so": "1bb85220efc78024df0b709a5c337739f4ce4e98812ab73265bd32dc1d86e0d1",
	"libtcl9tkimgxbm2.0.1.so":    "441e36b2951aabc879d16461209951a7e11c2b70da65b1ced7471d62d9e22391",
	"libtcl9tkimgxpm2.0.1.so":    "e2714215efef5e9406b617290b5d56dc5c093e75d8e54bc2f44b7c3c44e504b5",
	"libtcl9zlibtcl1.3.1.so":     "e96632300e5dfeb87501d412ce39d40bd320ccc99fd2e54bd13daa18170d6183",
	"libtk9.0.3.zip":             "e9ecf3d651d36af8fb43b366bb8a794f55df6d7e1ef33e575ba482325f0c745f",
}
