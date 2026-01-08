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

//go:embed embed/windows/arm64/lib.zip
var libZip []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtk9.0.3.zip":         "ccef1a17e98a58209dad572406bda452130e272b46e478be37e9f2727e8b25cc",
	"libtommath.dll":         "907b9c7860fc07231f1e238551715e5d813283807f52dc383dae0cb47a879d29",
	"tcl90.dll":              "792622debf0f43b33c6cda4d98890d6d3033db6396fafea20257e196321fec8b",
	"tcl9dde14.dll":          "c6900546f16c3eb1e9b280a18520e28f8abe764deb8d2931d71c2ece83ead85b",
	"tcl9jpegtcl960.dll":     "8e2f2fa4a9f5202cef52d4f5aae3183046efcc8c8b43ed394a52b6de4b39f853",
	"tcl9pngtcl1644.dll":     "dd3a1bc21e24fd298e222cfabfa3c9e5ff820c2063600179106226f4360e85e3",
	"tcl9registry13.dll":     "b1ef174251120aed30221b3f2e37d961921fbb9f5dfd3e6ed454d0e8041fe557",
	"tcl9tifftcl470.dll":     "bc620d82c0690cab912007b4b9228280e9486a9cdf7a629ff4d8d6731c704d0f",
	"tcl9tk90.dll":           "555f0d07172c20ede7ed3b245884bb02bf527db1cd73a3673eba9ab52ad948db",
	"tcl9tkimg201.dll":       "46c3c2d112bc8592b1ebfa2fac1fa35c88c183800125098e041f21a259770e7d",
	"tcl9tkimgbmp201.dll":    "0cec0a3cb11a8fbb5e0c8e944fb17b763ce3fc130ad5ffc51d0bbcbfcd756b3a",
	"tcl9tkimgdted201.dll":   "709695dfe12ff029cb6459b3cbf044c840e20a93017f11b06b4a977cca1b9c39",
	"tcl9tkimgflir201.dll":   "343d9f8eea1f266a721cf2cf3877f04301103226942033a40cafd93feae9eebb",
	"tcl9tkimggif201.dll":    "c243bd4178cfe89d525310cb7fa8dbaa1dd3a4a7f846627b3f54c42711747b41",
	"tcl9tkimgico201.dll":    "34f3fdca33881bba15551ca8b4684ef51b49116df314baae528d36cd15e6e192",
	"tcl9tkimgjpeg201.dll":   "3a1dd7b066548e0c45cc86f1fd1c4fa6df7789f17588f0a55d35d422e5fe8951",
	"tcl9tkimgpcx201.dll":    "4a2e5a079ae445f3a080d340de8de81251f26ff1e5bd71b96b383685fda46263",
	"tcl9tkimgpixmap201.dll": "00bb5fbe7a005b03bbb125d92b592a33b61f94816bc4b58bfdf485acb3398cd4",
	"tcl9tkimgpng201.dll":    "f0b9190501ad8808e6cf456c50f1104d2229d0a7dd2a63dedc8d41a28a097922",
	"tcl9tkimgppm201.dll":    "79f9e7f0d09d514be7f216dde0dddcd80baef6c7ab7ed5adac91e9e4e824deb8",
	"tcl9tkimgps201.dll":     "a6dd0e53af59b05a2e649b1c778a8507534b5c506dbc18f2cd2d7ed720721d57",
	"tcl9tkimgraw201.dll":    "820a3348409a979408df172806f8b5abf755efea3b7f58efe8349201d109add5",
	"tcl9tkimgsgi201.dll":    "a372cfcbacf9d76ab067d8158341e541f6b14b6fc89460d530720c201d3c6976",
	"tcl9tkimgsun201.dll":    "a62abda29ce331b502f929c1093832899a6492bd2d04f08bc9d1c45d309b48c6",
	"tcl9tkimgtga201.dll":    "e1b21b3277925a934108f434635d05d7012306ad87ee0577d2bcc6902bb9ae0f",
	"tcl9tkimgtiff201.dll":   "c2badd7c243c7447909f646bb35a4f16f8f7384e2990826b62b8fe8556d6c547",
	"tcl9tkimgwindow201.dll": "47f430b2f74ac1cab4087574f40d0729806a303c2c403acdd591c5239ff5c600",
	"tcl9tkimgxbm201.dll":    "f27567e606001df14f3be90260461de1451a673c1dde512520b972a6e90e279a",
	"tcl9tkimgxpm201.dll":    "80d8d2d22cfcf05fba0b86d4c96ca63bd2205cdf60ae0941e09577ae0c4c2f7d",
	"tcl9zlibtcl131.dll":     "26a2192fd30846d7dd01b10609191c1e09d04aeed6a7ca0efea76ff7ee92c255",
	"tcldde14.dll":           "cc471253279b30b952957ad011bab0413de237a38d4e160babe146c765792e77",
	"tclregistry13.dll":      "9d44b7e5623260d37afdb7b354cfa3c6b22cd5b0de14bb6b59a37a129f6073d8",
	"zlib1.dll":              "6f10a76dcc2c831d1f08d98c0b345afa0911bec0238fcba357b612ccc6ab5d81",
}
