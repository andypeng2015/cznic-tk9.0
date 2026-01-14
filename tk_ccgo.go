// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux && (386 || arm || loong64 || ppc64le || riscv64 || s390x)

package tk9_0 // import "modernc.org/tk9.0"

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"modernc.org/libc"
	libtcl "modernc.org/libtcl9.0"
	tcllib "modernc.org/libtcl9.0/library"
	libtk "modernc.org/libtk9.0"
	tklib "modernc.org/libtk9.0/library"
	tcl "modernc.org/tcl9.0"
	"modernc.org/tk9.0/cgo"
	"modernc.org/tk9.0/internal/img"
)

const (
	tclLibZip        = "tcl_library.zip"
	tclLibMountPoint = "/lib/tcl"
	tkLibZip         = "tk_library.zip"
	tkLibMountPoint  = "/lib/tk"
)

var (
	interp *tcl.Interp

	shasig = map[string]string{
		// other
		"tcl_library.zip": "a110318d8ae64708dde9716a1420e4bc40e8ade4a5651a781b3ee0dccc62f05a",
		"tk_library.zip":  "5ce5f05cd865c062259c8952a6a0a246b4585c351d297bc24150fdb4fbad7c1c",
	}

	tclEventCallback = __ccgo_fp(tclEventProc)
)

func lazyInit() {
	if initialized {
		return
	}

	runtime.LockOSThread()
	initialized = true

	var tls *libc.TLS

	defer func() {
		commonLazyInit()

		go func() {
			for f := range eventQueue {
				postEvent(tls, f)
			}
		}()
	}()

	var cacheDir string
	if cacheDir, Error = getCacheDir(); Error != nil {
		return
	}

	tls = libc.NewTLS()
	zf1 := filepath.Join(cacheDir, tclLibZip)
	zf2 := filepath.Join(cacheDir, tkLibZip)
	var cs uintptr
	if cs, Error = libc.CString(fmt.Sprintf(`
zipfs mount %s %s
zipfs mount %s %s
`, zf1, tclLibMountPoint, zf2, tkLibMountPoint)); Error != nil {
		return
	}

	p := libtcl.XTcl_SetPreInitScript(tls, cs)
	if p != 0 {
		panic(todo("Tcl_SetPreInitScript internal error: %s", libc.GoString(p)))
	}

	if interp, Error = tcl.NewInterp(map[string]string{
		"tcl_library": fmt.Sprintf("//zipfs:%s/library", tclLibMountPoint),
		"tk_library":  fmt.Sprintf("//zipfs:%s/library", tkLibMountPoint),
	}); Error != nil {
		return
	}

	tls = interp.TLS()
	h := interp.Handle()
	if rc := libtk.XTk_Init(tls, h); rc != libtk.TCL_OK {
		interp.Close()
		Error = fmt.Errorf("failed to initialize the Tk subsystem")
		return
	}

	threadID = libtcl.XTcl_GetCurrentThread(tls)

	if Error = interp.RegisterCommand("eventDispatcher", eventDispatcher, nil, nil); Error == nil {
		setDefaults()
	}

	if rc := img.XTkimg_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimg_Init")
		return
	}

	if rc := img.XJpegtcl_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Jpegtcl_Init")
		return
	}

	if rc := img.XTkimgjpeg_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgjpeg_Init")
		return
	}

	if rc := img.XTkimgbmp_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgbmp_Init")
		return
	}

	if rc := img.XTkimgico_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgico_Init")
		return
	}

	if rc := img.XTkimgpcx_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgpcx_Init")
		return
	}

	if rc := img.XTkimgxpm_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgxpm_Init")
		return
	}

	if rc := img.XZlibtcl_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Zlibtcl_Init")
		return
	}

	if rc := img.XPngtcl_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Pngtcl_Init")
		return
	}

	if rc := img.XTkimgpng_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgpng_Init")
		return
	}

	if rc := img.XTkimgppm_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgppm_Init")
		return
	}

	if rc := img.XTkimgtga_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgtga_Init")
		return
	}

	if rc := img.XTifftcl_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tifftcl_Init")
		return
	}

	if rc := img.XTkimgtiff_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgtiff_Init")
		return
	}

	if rc := img.XTkimgxbm_Init(tls, h); rc != 0 {
		Error = fmt.Errorf("failed to initialize the img subsystem: Tkimgxbm_Init")
		return
	}
}

func getCacheDir() (r string, err error) {
	if r, err = os.UserCacheDir(); err != nil {
		return "", err
	}

	r0 := filepath.Join(r, "modernc.org", libVersion, goos)
	r = filepath.Join(r0, goarch)
	fi, err := os.Stat(r)
	if err == nil && fi.IsDir() {
		if checkSig(r, shasig) {
			return r, nil
		}

		os.RemoveAll(r) // Tampered or corrupted.
	}

	os.MkdirAll(r0, 0700)
	tmp, err := os.MkdirTemp(r0, "")
	if err != nil {
		return "", err
	}

	zf := filepath.Join(tmp, tclLibZip)
	if err = os.WriteFile(zf, []byte(tcllib.Zip), 0660); err != nil {
		return "", err
	}

	zf = filepath.Join(tmp, tkLibZip)
	if err = os.WriteFile(zf, []byte(tklib.Zip), 0660); err != nil {
		return "", err
	}

	if err = os.Rename(tmp, r); err == nil {
		return r, nil
	}

	cleanupDirs = append(cleanupDirs, tmp)
	return tmp, nil
}

func eval(code string) (r string, err error) {
	if dmesgs {
		defer func() {
			dmesg("code=%s -> r=%v err=%v", code, r, err)
		}()
	}

	if !initialized {
		lazyInit()
		if Error != nil {
			return "", Error
		}
	}

	return interp.Eval(code, tcl.EvalDirect)
}

func evalv(words ...string) (r string, err error) {
	if dmesgs {
		var sb strings.Builder
		for i, w := range words {
			if i > 0 {
				sb.WriteByte(' ')
			}
			if len(w) > 50 {
				sb.WriteString(fmt.Sprintf("%q...", w[:50]))
			} else {
				isBinary := false
				for _, c := range w {
					if c < 32 && c != '\t' && c != '\n' && c != '\r' {
						isBinary = true
						break
					}
				}
				if isBinary {
					sb.WriteString("[binary data]")
				} else {
					sb.WriteString(w)
				}
			}
		}
		dmesg("", sb.String())

		defer func() {
			if r != "" || err != nil {
				s := r
				if len(s) > 256 {
					s = s[:256] + "..."
				}
				dmesg("result=%v err=%v", s, err)
			}
		}()
	}

	if !initialized {
		lazyInit()
		if Error != nil {
			return "", Error
		}
	}

	var freeList []unsafe.Pointer

	objv, _ := malloc(int(unsafe.Sizeof(uintptr(0)) * uintptr(len(words))))
	if objv == 0 {
		return "", fmt.Errorf("OOM")
	}

	freeList = append(freeList, unsafe.Pointer(objv))

	defer func() {
		for _, v := range freeList {
			free(uintptr(v))
		}
	}()

	tls := interp.TLS()
	for i, v := range words {
		cs, _ := cString(v)
		if cs == 0 {
			return "", fmt.Errorf("OOM")
		}

		freeList = append(freeList, unsafe.Pointer(cs))

		p := libtcl.XTcl_NewStringObj(tls, cs, libtcl.TTcl_Size(len(v)))
		libtcl.XTcl_IncrRefCount(tls, p)
		unsafe.Slice((*unsafe.Pointer)(unsafe.Pointer(objv)), len(words))[i] = unsafe.Pointer(p)
	}

	defer func() {
		objSlice := unsafe.Slice((*uintptr)(unsafe.Pointer(objv)), len(words))
		for _, p := range objSlice {
			libtcl.XTcl_DecrRefCount(tls, p)
		}
	}()

	switch rc := libtcl.XTcl_EvalObjv(tls, interp.Handle(), libtcl.TTcl_Size(len(words)), objv, 0); rc {
	case tcl_ok, tcl_return:
		return tclResult(), nil
	default:
		return "", fmt.Errorf("rc=%v: %s", rc, tclResult())
	}
}

func tclResult() string {
	r := libtcl.XTcl_GetObjResult(interp.TLS(), interp.Handle())
	if r == 0 {
		return ""
	}

	if r = libtcl.XTcl_GetString(interp.TLS(), r); r != 0 {
		return goString(r)
	}

	return ""
}

func eventDispatcher(data any, interp *tcl.Interp, argv []string) int {
	id, e, err := newEvent(argv[1])
	if err != nil {
		interp.SetResult(fmt.Sprintf("eventDispatcher internal error: argv1=`%s`", argv[1]))
		return tcl_error
	}

	h := handlers[int32(id)]
	e.W = h.w
	if len(argv) > 2 { // eg.: ["eventDispatcher", "42", "0.1", "0.9"]
		e.args = argv[2:]
	}
	switch h.callback(e); {
	case e.Err != nil:
		interp.SetResult(tclSafeString(e.Err.Error()))
		return libtcl.TCL_ERROR
	default:
		interp.SetResult(e.Result)
		return e.returnCode
	}
}

// Finalize releases all resources held, if any. This may include temporary
// files. Finalize is intended to be called on process shutdown only.
func Finalize() (err error) {
	if finished.Swap(1) != 0 {
		return
	}

	defer runtime.UnlockOSThread()

	if interp != nil {
		err = interp.Close()
		interp = nil
	}
	for _, v := range cleanupDirs {
		err = errors.Join(err, os.RemoveAll(v))
	}
	return err
}

func setResult(s string) (err error) {
	return interp.SetResult(s)
}

func cString(s string) (r uintptr, err error) {
	return libc.CString(s)
}

func callSplitList(cList uintptr, argcPtr uintptr, argvPtr uintptr) (r1 uintptr, r2 uintptr, err uintptr) {
	rc := libtcl.XTclSplitList(interp.TLS(), interp.Handle(), cList, argcPtr, argvPtr) // .SyscallN(splitListProc, interp, cList, argcPtr, argvPtr)
	if rc == tcl_error {
		err = libtcl.TCL_ERROR
	}
	return uintptr(rc), 0, err
}

var oom = errors.New("OOM")

// Internal malloc enabling parseList() in tk.go to not care about the target
// specific implemetations.
func malloc(sz int) (r uintptr, err error) {
	if r = libc.Xmalloc(interp.TLS(), libc.Tsize_t(sz)); r == 0 {
		err = oom
	}
	return r, err
}

// Internal free enabling parseList() in tk.go to not care about the target
// specific implemetations.
func free(p uintptr) (err error) {
	libc.Xfree(interp.TLS(), p)
	return nil
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func postEvent(tls *libc.TLS, f func()) (err error) {
	event := libtcl.XTcl_Alloc(tls, libc.Tsize_t(unsafe.Sizeof(goTclEvent{})))
	if event == 0 {
		return fmt.Errorf("OOM")
	}

	*(*goTclEvent)(unsafe.Pointer(event)) = goTclEvent{
		e: tclEvent{
			proc: tclEventCallback,
		},
		handle: uintptr(cgo.NewHandle(f)),
	}

	libtcl.XTcl_ThreadQueueEvent(tls, threadID, event, tcl_queue_tail)
	libtcl.XTcl_ThreadAlert(tls, threadID)
	return nil
}

// typedef int (Tcl_EventProc) (Tcl_Event *evPtr, int flags);
func tclEventProc(tls *libc.TLS, evPtr uintptr, flags int32) int32 {
	handle := cgo.Handle((*goTclEvent)(unsafe.Pointer(evPtr)).handle)

	defer handle.Delete()

	switch x := handle.Value().(type) {
	case func():
		x()
	default:
		panic(todo("unsupported event type: %T", x))
	}

	// This tells Tcl that the event has been processed and that Tcl should free
	// the event struct itself using Tcl_Free. This matches our Tcl_Alloc call.
	return 1
}
