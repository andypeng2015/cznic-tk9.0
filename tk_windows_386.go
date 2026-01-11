// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tk9_0 // import "modernc.org/tk9.0"

import _ "embed"

const (
	tclBin = "tcl90.dll"
	tkBin  = "tcl9tk90.dll"
)

var moreDLLs = []*dllInfo{
	{"tcl9tkimg201.dll", "Tkimg_Init"},
	{"tcl9jpegtcl960.dll", "Jpegtcl_Init"},
	{"tcl9tkimgjpeg201.dll", "Tkimgjpeg_Init"},
	{"tcl9tkimgbmp201.dll", "Tkimgbmp_Init"},
	{"tcl9tkimgico201.dll", "Tkimgico_Init"},
	{"tcl9tkimgpcx201.dll", "Tkimgpcx_Init"},
	{"tcl9tkimgxpm201.dll", "Tkimgxpm_Init"},
	{"tcl9zlibtcl131.dll", "Zlibtcl_Init"},
	{"tcl9pngtcl1644.dll", "Pngtcl_Init"},
	{"tcl9tkimgpng201.dll", "Tkimgpng_Init"},
	{"tcl9tkimgppm201.dll", "Tkimgppm_Init"},
	{"tcl9tkimgtga201.dll", "Tkimgtga_Init"},
	{"tcl9tifftcl470.dll", "Tifftcl_Init"},
	{"tcl9tkimgtiff201.dll", "Tkimgtiff_Init"},
	{"tcl9tkimgxbm201.dll", "Tkimgxbm_Init"},
}

//go:embed embed/windows/386/lib.zip
var libZip []byte

//go:embed embed/windows/386/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtk9.0.3.zip":         "ed481e6507cbd4ae855b5edcd95e6d4d66b5afaace9133fc969827fe91b60447",
	"libtommath.dll":         "7ff97843cde97215fcf4f087d61044cda01286630b486398117967e577e039e3",
	"tcl90.dll":              "cfcdf225dcd36c43522b78eb9418c860c6b0135e4b110d670c78701faf26b2bc",
	"tcl9dde14.dll":          "8e975c9f7bac4a5af0040e824f75f72a5944685e644461f607c6f580849ac116",
	"tcl9jpegtcl960.dll":     "1827c62e68e58db1c0ee9ed530be8a47c629f828037283c7cabd153e577afc9d",
	"tcl9pngtcl1644.dll":     "cf6f5886948d38cf106fd393394c02b4c37b25e1537714dd6ee85e2577b83bc5",
	"tcl9registry13.dll":     "ddc012519b10cb6373143fbdcef3758b4f6523f9b9507be7ea72c8e8ed6a3bef",
	"tcl9tifftcl470.dll":     "27504f533e2b05b31abd33f7e45774467a9e240f85d773db3b74560cd68cc68d",
	"tcl9tk90.dll":           "5eb64b5cc7bd4cbc17e79cc3374ae84a5d20691e94d427620ad43855dfa2698a",
	"tcl9tkimg201.dll":       "8b8e5cc1d5eaa0ad97b244d0899d4bcf59265919723f4da64cbb3b08cfd44338",
	"tcl9tkimgbmp201.dll":    "4aee58efa0ab10f1d4d359156e60a5c5ab93edf531ed9b2f499425efcbbf336b",
	"tcl9tkimgdted201.dll":   "3f24cd8fcbc5d952ff6bdbb6e4971817d770da1d0e4a73f98af4eece56b597ef",
	"tcl9tkimgflir201.dll":   "b48115b51fe056dd95b80ad9528aaec4d32fc9688b9a9b9b2ad3de95ec8c25d1",
	"tcl9tkimggif201.dll":    "002bc993622eab4e2cb87af68c6073af600010090c69a1ff47d70a95e7f0b2bb",
	"tcl9tkimgico201.dll":    "a2b6ea5d120711e8892e3c7d94310eeec34fccf39785f5039e237509e6d601fd",
	"tcl9tkimgjpeg201.dll":   "610a693669bdeb3912775e98616ec07c2fd839bed7d8e0c9ef6153d0fc8d40dd",
	"tcl9tkimgpcx201.dll":    "416e65f9d09e271e87b6cd5b65fca2a0837a466b5822bdfdde30ae34cbf130aa",
	"tcl9tkimgpixmap201.dll": "c3db49d734564937b3188c13ddf1608f860ff88d5cf553485f4775fb1fd5d5c2",
	"tcl9tkimgpng201.dll":    "68e74d9d76e68271667fc47d44f4ca7615b41e96002fc22d47b5e7646f78a4a3",
	"tcl9tkimgppm201.dll":    "7e0de048d0d4dc7982f69092dd416da87baeaffdd3d47eceb9624460250cee9f",
	"tcl9tkimgps201.dll":     "8dea848a0d6d4d053b8bb05bbd74f7932c2dbfc3c75e6111df448f856644cbce",
	"tcl9tkimgraw201.dll":    "f017b941b6fdbdab9f2f04f7801e2f39b4e95ba5a60c41cb0a17728bb2547447",
	"tcl9tkimgsgi201.dll":    "63b958b8d16e5360283bb9c0f96c416ecd67b476a1631d93e6fadc30fe79d10c",
	"tcl9tkimgsun201.dll":    "5f2042cfe06cb78ef3e94fa7ca3332afd11e6d4b7a0f6f4e084d666abebdae7a",
	"tcl9tkimgtga201.dll":    "0f5d504938a3365d392de37e02cfb732795a113a15cc920c50786439027a6368",
	"tcl9tkimgtiff201.dll":   "d5a374730266271382d12bed1394aa0f7d8a7d37e62c89d6dda4503e44f3c093",
	"tcl9tkimgwindow201.dll": "0a369a3fdb74fd62a10d31b2e88cb48889adb7d2013be5ed02d7ec3a4538be24",
	"tcl9tkimgxbm201.dll":    "26b374646f6dcc1141af90df787342deb41d670664cb57909c080b4ccba8d295",
	"tcl9tkimgxpm201.dll":    "a086670525d357dfc6be0a8a70c736ecb80035922694e8bf80ae19066a414d34",
	"tcl9zlibtcl131.dll":     "58fed1802c51fffd89a45b70a1719f3edb6053853d5a2ec8b6586223ce3965f1",
	"tcldde14.dll":           "722be87f1aaf3840fbfec9b8631f83104e3067319e52a6320ff5e836c109c086",
	"tclregistry13.dll":      "659f9b6b4d1c3355cc5c1d8faeb6bdf36af4c5f41fd8f073d87e43b927e36a7b",
	"zlib1.dll":              "60f637680d84a0717cbee4cbf219b6215ca1f21fe0b32c8de2819c328c72ef15",
}
