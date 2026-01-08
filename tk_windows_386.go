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

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtk9.0.3.zip":         "5c84726f9ad0f0300859352533809fa6b74d675f5c5add158492abb942a6c246",
	"libtommath.dll":         "7ff97843cde97215fcf4f087d61044cda01286630b486398117967e577e039e3",
	"tcl90.dll":              "129a70dba09c4295e599ca15db18c7c453dd4f7e69f39ba0ebd3c5e9b3fed2ab",
	"tcl9dde14.dll":          "461e0c24196f5cb422f4d9a1903d9e910e286a1031834fc74bb0a1877065bf23",
	"tcl9jpegtcl960.dll":     "d361b714521052ed0f646105bb14750c3056bd02d2e70d5bb35f88f7e9e547e0",
	"tcl9pngtcl1644.dll":     "70ffa73d17990430b53d5fddb9966f3a3fd939621d0db5a089af6ea0f6c05ae4",
	"tcl9registry13.dll":     "3e697c70c75e3c84d3ab58f78b4a749a379790fcc98fa5c92862bc9235d0da5c",
	"tcl9tifftcl470.dll":     "bae6a0f82e453d4e30d22217848e28c2dabbff78ab3891a011da516220ab956a",
	"tcl9tk90.dll":           "da3b731c7cb83dd022f36b02c4d039fb3b1a6a88806688eaa2ff60d52cce5d99",
	"tcl9tkimg201.dll":       "8ed8d58c1334eaf9969ba28caf3585474000f3258f4c18f32143e1476c85d4eb",
	"tcl9tkimgbmp201.dll":    "61ff446557f45e2aef1ba840b6cfc0baf9e537cfab1b6e280d2ee570b0f6ca6c",
	"tcl9tkimgdted201.dll":   "31a04f91a1ea9f27fa725f816bc5a315da1224777705d72a73867556a3a49f4a",
	"tcl9tkimgflir201.dll":   "5e5c5bdba357ac34b94cb6ed4c953d5e12c28948d0069f6d837aeab2c586e701",
	"tcl9tkimggif201.dll":    "bdf3de7decd3de3d747c4d49f6803d9c557df62d0f1ce0fdc9b27be9abe0b042",
	"tcl9tkimgico201.dll":    "a1d955e4b94d51620a837c222102c13aa122df6ffb95c3a4d5cc59aa25a6b492",
	"tcl9tkimgjpeg201.dll":   "908b0b8d311958527aaf86778696ca4296de38a8cf87efc947f07e1f27c77bab",
	"tcl9tkimgpcx201.dll":    "8141104327d5a85a990413b41e45c27f87164324160a3d5ea56c163d9e78fcc4",
	"tcl9tkimgpixmap201.dll": "251083a21c4bb2fe2bf50d4b75da9aa5db7191ee1ad55df5398c495d48bc058e",
	"tcl9tkimgpng201.dll":    "155c1374319ae58e3d2dd651fd67587db295d2ff7fdd4e3d3dee9ae6c6321a97",
	"tcl9tkimgppm201.dll":    "7be091f58547ebcba5f66e2c23589f611ec3fa16db0c14a2fb472dc87db04d5b",
	"tcl9tkimgps201.dll":     "4cd4b9aa4e4d4b368d1350a23551e5d13ba822440eeaed3ade6c133360952ef3",
	"tcl9tkimgraw201.dll":    "e9ff31de4e61ab028b86c76583b1b53d91c1118c89f4aa6a6abe01ae7f504ba0",
	"tcl9tkimgsgi201.dll":    "730b24d206e089d52e92ded985a276b47ba01ac336e631adbb04f2b0d5e8b5f2",
	"tcl9tkimgsun201.dll":    "8042c894172987212aa9c2871116ab4ccdb81546ace1d461902d1ed2f7c67222",
	"tcl9tkimgtga201.dll":    "102ab2880fbd7acc8094a0addac2586ca378f210da7085ac0beb30a45197aace",
	"tcl9tkimgtiff201.dll":   "a7f5f3602fb9a4d625dde8215c5a402146142c6d9fcb365576b0fe7371b73d45",
	"tcl9tkimgwindow201.dll": "edcfc26dbf427dcf15c32a18c56f7d9181aaa3dcd1edeaab66da50852231846f",
	"tcl9tkimgxbm201.dll":    "3dae67c2cc63dab313c4bfada84cb2d2e802f485d29d12bc1ba7384a315f1478",
	"tcl9tkimgxpm201.dll":    "fe864d7b29c4cbfea49d0707f08ac8c88b2ec92929fab3c23c3cc653a816acfd",
	"tcl9zlibtcl131.dll":     "907fa22465cb1b2ea653a7e6230c07a73188c3dde76b5bc696d2c4938fb54a93",
	"tcldde14.dll":           "7fa9bcc5bf409db6248330fe12ce0644dc8944bddcb8bc4008adfbe5dfb1ade8",
	"tclregistry13.dll":      "7962da14dfa92ee5e670155239be75587bfd2ff58db59e3bc0a68a4c71f0cbab",
	"zlib1.dll":              "60f637680d84a0717cbee4cbf219b6215ca1f21fe0b32c8de2819c328c72ef15",
}
