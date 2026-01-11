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

//go:embed embed/windows/arm64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtk9.0.3.zip":         "945b4763500e32396fdf64eb51c4be11f30bad760a86ded6a069739b7f196e6d",
	"libtommath.dll":         "907b9c7860fc07231f1e238551715e5d813283807f52dc383dae0cb47a879d29",
	"tcl90.dll":              "1c9b215572a59396af2c23c584bb8dfd258e5fa33089cf6ac8673d95c0dfcd63",
	"tcl9dde14.dll":          "3e256d8c0fd7652004b834dca748ef32e5ab655f3f48b9ffafbe168bd5c85399",
	"tcl9jpegtcl960.dll":     "06fa3e1317a5d2e09433a139ff4114dbf5b635a32a23b5d916718fc096084eda",
	"tcl9pngtcl1644.dll":     "ae00d70ef6d7d275c214b501eb97013452da5a32c5c90cc3b5c28c1510a92ac4",
	"tcl9registry13.dll":     "f059b4a35a34e0a71a8c2fcc17177f5b77d501d5cc3eef6aff88787f2b34f9e1",
	"tcl9tifftcl470.dll":     "d1b2db4ce3432ec1af2d3972efb21a55d2fa0f6dd15ad95bbfc2c59126e0eaf5",
	"tcl9tk90.dll":           "a7f6321d8d874c57e99535e7b7be470b0a1d77c287a9104124f6374049195c12",
	"tcl9tkimg201.dll":       "671593ab26424f52258ca2c896123799d284099386b64de9961d4b088a10ca8c",
	"tcl9tkimgbmp201.dll":    "160d5d80ce1cf801693f9f08c5c2ca347ad2e7324208e51f75681d284a6827e4",
	"tcl9tkimgdted201.dll":   "932cd3acaa3e86e821fbfa6f865808db4450c6dc17dcc125e5d1aefc6d5d52f1",
	"tcl9tkimgflir201.dll":   "15b453107a4529f892d86d86554f49b7bc6ec572c4597fe109876cb6f7d1f0b1",
	"tcl9tkimggif201.dll":    "788e9eebfa2f0fcad2ff0618182bab6195cb49bc1dce4759faa0afa09b659f07",
	"tcl9tkimgico201.dll":    "0f01df45d3f7b0bb935b77399c48ac3e38e984a075a67a89035909fe11c133a6",
	"tcl9tkimgjpeg201.dll":   "2096b67a173b5094171869d895d842cdd948e82ce88f0b8d1acf0dc79bb9f28b",
	"tcl9tkimgpcx201.dll":    "53e3635de9841f47479c883fb2fb99675f8f561c6eeb963d6747e58c76eac080",
	"tcl9tkimgpixmap201.dll": "f33ef0cd03c518f7237120b233d83a81b4518d9b51cec86dda889a18b6f15d07",
	"tcl9tkimgpng201.dll":    "3daaee751826377350f8579e75fc8b6c3fb58c956f148d0f32db1f7fe8cccfcc",
	"tcl9tkimgppm201.dll":    "8d19d6e420fbb3dd0e9d1d4d65639aa819e292b316db13a3851dda72cea4754e",
	"tcl9tkimgps201.dll":     "d2c24e2c82f29dda699915d4e33fcc70550dfca2568bbcd7d64418f31fa51d6f",
	"tcl9tkimgraw201.dll":    "2b10496f4bae657c20a7feac64979ee6e279ed6473af6fafea90ea0f654d8666",
	"tcl9tkimgsgi201.dll":    "f5c1444eb28b93edcf1954ba26e5cac4d84236ae2c39b549f90c30f6a4220a7e",
	"tcl9tkimgsun201.dll":    "d070401f151003739705bec1b1f84babe12cbe9f7f638d8f81c21c8b4f9daf62",
	"tcl9tkimgtga201.dll":    "7dee27330e581f8516db175f88d4ce60ee60017127446e5cc3cfbbe2914a1d11",
	"tcl9tkimgtiff201.dll":   "9163e08ac7b87a2ad37046b0ce09413e82cffcf5e2d345555a99f370f1fc96a5",
	"tcl9tkimgwindow201.dll": "c145643aba411a06b4d2361a7e966d4a51312516433f4bb0b04b67189c2e2640",
	"tcl9tkimgxbm201.dll":    "c0578cc54f57f71d97dbe54fbed10f756a9a6c402a1512a8acefdc96e072f5e9",
	"tcl9tkimgxpm201.dll":    "b2dd90f001b86111d252c28f2062317046c257f38fc2dc66bfd76dc37dc439ea",
	"tcl9zlibtcl131.dll":     "504bcf3558ae487dd41b99a2509a2f0d5b1269e42a85934c6a34b7daf549fb4a",
	"tcldde14.dll":           "21b4b2e9443cc6e17947bd2fcfe9c62337aaf50247dcf4d36e580e48913f2d40",
	"tclregistry13.dll":      "ac72da0a200d5a521180d497a91fb27734f5ae0b98c6fa80707e6263776e4c30",
	"zlib1.dll":              "6f10a76dcc2c831d1f08d98c0b345afa0911bec0238fcba357b612ccc6ab5d81",
}
