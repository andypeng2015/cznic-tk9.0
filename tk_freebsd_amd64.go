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

//go:embed embed/freebsd/amd64/lib.zip
var libZip []byte

//go:embed embed/freebsd/amd64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.so":               "bed4d84819709bb7dde6effb2d5e6f2c8900ab669212a85c942e70129631fd3d",
	"libtcl9jpegtcl9.6.0.so":     "f8388ff2c2c58f21f010b1b2713acf7f1d2ecfcfcb0f3538c675c22a22cee3dc",
	"libtcl9pngtcl1.6.44.so":     "7766da744f02321608636d939461a900e75b9dabfd9c32b7eb30eaed99389666",
	"libtcl9tifftcl4.7.0.so":     "c21e7688506340bedbece92fd851579b3ba8e37a011f02e6ff6f4c3c04e645b6",
	"libtcl9tk9.0.so":            "f4ea4258d53c39013a9f8d4d6adaf1d5acfb708917183c9bbd790abaa018eebd",
	"libtcl9tkimg2.0.1.so":       "21d2ff9b6f0770326bfe2807d75b082eb38e9d286f6fffd978f45a5e10f42ca8",
	"libtcl9tkimgbmp2.0.1.so":    "71fa92de5fd870a26e4dbe427695d6d0b5bcf2f7153a319f68ed4e5b17fb2765",
	"libtcl9tkimgdted2.0.1.so":   "246bdd398bcfc4a191016dc1967c52ae067caa2dab4afde88b2e129346c89348",
	"libtcl9tkimgflir2.0.1.so":   "4986070386a7d6ec279274436eaa4a346fd7df1540c4b011f7c6835b6a81e2e3",
	"libtcl9tkimggif2.0.1.so":    "58d83b075ef51ffd001bacd2bc30dd49106727c5959b7ab5f4800435315328e3",
	"libtcl9tkimgico2.0.1.so":    "5ec9e83754ae0c4335e39f34179f47d0921fde577931a7fe58f8b2c86ec3c481",
	"libtcl9tkimgjpeg2.0.1.so":   "36e35e658ecfe1e6d0ed1d640e2b249192a92ca542e7b1f5b435c92dcdddc03b",
	"libtcl9tkimgpcx2.0.1.so":    "b2547867b817aa7318f4b27526d48174842a41f4a396d00b8d1f759b001a15de",
	"libtcl9tkimgpixmap2.0.1.so": "4a8125bf0cfb63773c8e3954e445763076832dcd15907aa4a5bc5001fc480531",
	"libtcl9tkimgpng2.0.1.so":    "6903d4e6e42b6b4897e189e02265b4525973eb6a6a3cd1884a681b632cc3e021",
	"libtcl9tkimgppm2.0.1.so":    "1fc60177fe1485b896283ee725701cd8f008b8e06d372c7e68706060d869435e",
	"libtcl9tkimgps2.0.1.so":     "3cd7c3dcbae79071cff7fedbe424a7c98fd3df61656782e8848c47a7d53a8bfa",
	"libtcl9tkimgraw2.0.1.so":    "6e6ed7075e436f907dfcb6a321a6971f679758cd7c09380a6dfc96fb159bc6ec",
	"libtcl9tkimgsgi2.0.1.so":    "bcee7afcd0a75eddb1fe120c72e709b1bfa0678d7876b6f72571372ca0953a3e",
	"libtcl9tkimgsun2.0.1.so":    "63bb1b8ef12752b5e480cf2df4612cf0342d192c2ebcb49e632071aed9b51ea0",
	"libtcl9tkimgtga2.0.1.so":    "d28872fbbf1a4ad25baccb623d928f66df5fd2de7d276202bd38deb29d087f64",
	"libtcl9tkimgtiff2.0.1.so":   "05dda3b9fdb2f40a56b85fa444cde93fe638f7ea2a6108e8f39cf350763611b0",
	"libtcl9tkimgwindow2.0.1.so": "6bf82a99a1ce44bb3f238c8d71be97b89d058079e4b6a25e7c113a24df4d1475",
	"libtcl9tkimgxbm2.0.1.so":    "ed6b2826293d17b1db3a32a861b7173ad4cedf8a97fc9acf140fbba099b57999",
	"libtcl9tkimgxpm2.0.1.so":    "dc602b1d2307c6e79e579890b3a12804f80b4da67089b2a630ee04afeced3100",
	"libtcl9zlibtcl1.3.1.so":     "850a827b78cc015bf824d60301067bc65d5482030b2c72ed191cdc429048eaf4",
	"libtk9.0.3.zip":             "fe779e4f6d00390ba3729556f5bf666657d4449031eab80f40b4e1b06edc4494",
}
