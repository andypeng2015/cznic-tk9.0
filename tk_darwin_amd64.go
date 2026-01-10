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

//go:embed embed/darwin/amd64/lib.zip
var libZip []byte

//go:embed embed/darwin/amd64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.dylib":               "0225a7fb0d466c0399eef2e548bfd476464fd6cf6ec3a4aaa14105943174c03c",
	"libtcl9jpegtcl9.6.0.dylib":     "3fa4821ad590795eaf1332a89ad0cc045250b34bbe86e6d5be04b8c8f78837f6",
	"libtcl9pngtcl1.6.44.dylib":     "805ba2f9ed38594c1721d6fe5909753c3ecd566d7c51b84cf8f6b74874d21d49",
	"libtcl9tifftcl4.7.0.dylib":     "5635b6a2ebd68db809c555d9888405c430d3fc3a9e08d626288ef2383cb86d00",
	"libtcl9tk9.0.dylib":            "d1ed8ef41b16b9aef5e570cb8c50fe96615c040480489f507dac41eebc51c406",
	"libtcl9tkimg2.0.1.dylib":       "22326eeab60c00fa017121cd44e17fa80fabaa4a36963cc7372713b988c132ff",
	"libtcl9tkimgbmp2.0.1.dylib":    "ce0a560c2e6929853b9b2f3244f58f194e0d67e1d84570382f3ef4e1fc2e3d53",
	"libtcl9tkimgdted2.0.1.dylib":   "d069d8e27e829655aab02781d1e6f981db445df6d92cb0ec20ad7c7fd2293bd1",
	"libtcl9tkimgflir2.0.1.dylib":   "52c7a0d6904e37c721c01d20c201ce16e7e0034268af3e047d80189893c71cbb",
	"libtcl9tkimggif2.0.1.dylib":    "7f6b499af6eef161f82fc437dc7f57512fc4c3e5afd9e59feaa282aecca966a5",
	"libtcl9tkimgico2.0.1.dylib":    "d01c77680375b8e5cd693c12759d09df5435ff4b5ba5c7a2708ee21515c9a52e",
	"libtcl9tkimgjpeg2.0.1.dylib":   "32d075bad5e84543c58242e1802cd2ea9c35736959ab4fe3fde2b81f3b8273c7",
	"libtcl9tkimgpcx2.0.1.dylib":    "c8499a16b45aee31d32bf6f2185e189bc2ebbd5186219d216717470e5401b661",
	"libtcl9tkimgpixmap2.0.1.dylib": "4d146ccf76785bf146a2481994277cb87c7b697b37492f87eaf9a48e81de9549",
	"libtcl9tkimgpng2.0.1.dylib":    "5ae9ef6d35f9bf97dce4206ad794b5a7807e986b90091d12da62b38fb10b3e49",
	"libtcl9tkimgppm2.0.1.dylib":    "bcfeeac5e8f2f178fcae1bce90fdf471e69801105dc5c32a14a83aa386ad60b4",
	"libtcl9tkimgps2.0.1.dylib":     "90c9a6d53a3c9dba914ee14d3b3ebd106d063d3ba767585c44674d18d64db7bd",
	"libtcl9tkimgraw2.0.1.dylib":    "a9823ca3c41c0f5630ce3b521432b6fd27ba3ac196f27a29de35917d259b6a88",
	"libtcl9tkimgsgi2.0.1.dylib":    "4af3bc011bcb3489a6ff4c327261487d6036054cf2a1e2bc1acae7c97dc0c524",
	"libtcl9tkimgsun2.0.1.dylib":    "84e86d20c054f4e2110e4ba5338a8e3047adebac9a31575af8857c2eba39109c",
	"libtcl9tkimgtga2.0.1.dylib":    "2217d73f99a23c4c14bce095b6568df19c21357ef20d6c4ca968b85c608808b3",
	"libtcl9tkimgtiff2.0.1.dylib":   "ea8ed94f5c9e02bf48bf67c0f84834d2015cace48343244fb980526564d8ac12",
	"libtcl9tkimgwindow2.0.1.dylib": "acbbf5c59cbf1ec1d4d45a46212a215d5dc169eba6f5f1a9255945689997db0d",
	"libtcl9tkimgxbm2.0.1.dylib":    "020f0194188a4e86107172c4969f0c8fabc2e0584e3f8c5c30b7c7ddf6c7b64f",
	"libtcl9tkimgxpm2.0.1.dylib":    "4076167365545f011643db42eef1dda33b1d054082791a6f942c212cfa6bf321",
	"libtcl9zlibtcl1.3.1.dylib":     "99a6aa6f0a04cbe56011187353599a54eff499b8a6520be677ec33f21cd81e56",
	"libtk9.0.3.zip":                "e7305aeaf24c85a157c14314195553ee8cf867c1f5e3f7085b4c14891283c982",
}
