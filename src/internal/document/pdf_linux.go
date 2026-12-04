//go:build linux && !localtest && (amd64 || arm64)

package document

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// PDF extraction is a separate, bounded process, not an in-process parser.
// Never run Poppler in the host filesystem or network namespace. The only
// document input is inherited stdin; stdout is plain text. This feature fails
// closed on hosts without unprivileged user/mount/PID/network namespaces.
const PDFWorkerArg = "-internal-pdf-worker"
const PDFProbeArg = "-internal-pdf-probe"
const PDFRenderArg = "-internal-pdf-render"
const maxPDFPage = 10000
const maxPDFImage = 12 << 20
const pdfPixels = 1600

var ErrPDFIsolation = errors.New("isolation PDF indisponible")

// Bounded output buffer; excess bytes are drained, never retained.
type pdfBuffer struct {
	raw       []byte
	limit     int
	truncated bool
}

func (b *pdfBuffer) Write(p []byte) (int, error) {
	n := len(p)
	remaining := b.limit - len(b.raw)
	if remaining < 0 {
		remaining = 0
	}
	if len(p) > remaining {
		p = p[:remaining]
		b.truncated = true
	}
	b.raw = append(b.raw, p...)
	return n, nil
}

func runPDFWorker(ctx context.Context, input io.Reader, staging string, probe bool, page int) ([]byte, bool, error) {
	if page < 0 || page > maxPDFPage || probe && page != 0 {
		return nil, false, ErrFormat
	}
	if os.Geteuid() == 0 {
		return nil, false, ErrPDFIsolation
	}
	program := "/usr/bin/pdftotext"
	if page > 0 {
		program = "/usr/bin/pdftoppm"
	}
	st, e := os.Stat(program)
	if e != nil || !st.Mode().IsRegular() {
		return nil, false, ErrPDFIsolation
	}
	exe, e := os.Executable()
	if e != nil {
		return nil, false, ErrPDFIsolation
	}
	staging, e = filepath.Abs(staging)
	if e != nil {
		return nil, false, e
	}
	root, e := os.MkdirTemp(staging, "pdf-root-")
	if e != nil {
		return nil, false, e
	}
	defer os.Remove(root)
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	mode := PDFWorkerArg
	if probe {
		mode = PDFProbeArg
	}
	args := []string{mode, root}
	limit := TextLimit + 4
	if page > 0 {
		args = []string{PDFRenderArg, root, strconv.Itoa(page)}
		limit = maxPDFImage
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:                 unix.CLONE_NEWUSER | unix.CLONE_NEWNS | unix.CLONE_NEWNET | unix.CLONE_NEWPID | unix.CLONE_NEWIPC | unix.CLONE_NEWUTS,
		UidMappings:                []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Geteuid(), Size: 1}},
		GidMappings:                []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getegid(), Size: 1}},
		GidMappingsEnableSetgroups: false, Pdeathsig: syscall.SIGKILL,
	}
	cmd.Stdin = input
	cmd.Env = []string{"LANG=C.UTF-8", "PATH=/usr/bin"}
	cmd.WaitDelay = 2 * time.Second
	out := &pdfBuffer{limit: limit}
	cmd.Stdout = out
	// Never relay Poppler stderr (it may contain sensitive input fragments).
	if e = cmd.Run(); e != nil {
		var x *exec.ExitError
		if errors.As(e, &x) && x.ExitCode() == 125 {
			return nil, false, ErrPDFIsolation
		}
		if !errors.As(e, &x) && ctx.Err() == nil {
			return nil, false, ErrPDFIsolation
		}
		return nil, false, errors.New("extraction PDF refusée ou limitée")
	}
	return out.raw, out.truncated, nil
}

func ExtractPDF(ctx context.Context, filename, staging string) (string, bool, error) {
	f, e := os.Open(filename)
	if e != nil {
		return "", false, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 32<<20 || st.Size() < 5 {
		return "", false, ErrFormat
	}
	raw, limited, e := runPDFWorker(ctx, f, staging, false, 0)
	if e != nil {
		return "", false, e
	}
	a := accumulator{}
	a.add(string(raw))
	return a.text(), a.truncated || limited, nil
}

// Probe exercises exactly the isolation setup and then checks syscall and
// filesystem constraints in a child. It must not be used as proof of absence
// of parser or kernel vulnerabilities.
func ProbePDF(ctx context.Context, staging string) error {
	out, _, e := runPDFWorker(ctx, strings.NewReader(""), staging, true, 0)
	if e != nil {
		return e
	}
	if string(out) != "PDF-SANDBOX-OK" {
		return ErrPDFIsolation
	}
	return nil
}

func bindPDF(root, src string, dir bool) error {
	dest := filepath.Join(root, strings.TrimPrefix(src, "/"))
	if dir {
		if e := os.MkdirAll(dest, 0755); e != nil {
			return e
		}
	} else {
		if e := os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
			return e
		}
		f, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		if e = f.Close(); e != nil {
			return e
		}
	}
	if e := unix.Mount(src, dest, "", unix.MS_BIND, ""); e != nil {
		return e
	}
	return unix.Mount("", dest, "", unix.MS_BIND|unix.MS_REMOUNT|unix.MS_RDONLY|unix.MS_NOSUID|unix.MS_NODEV, "")
}

func dropPDFCaps() error {
	// Drop all bounding capabilities before clearing the effective/permitted sets.
	for c := uintptr(0); c < 64; c++ {
		if e := unix.Prctl(unix.PR_CAPBSET_DROP, c, 0, 0, 0); e != nil && !errors.Is(e, unix.EINVAL) {
			return e
		}
	}
	if e := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); e != nil {
		return e
	}
	// Prevent uid 0 inside this user namespace from regaining privileges on exec.
	const securebits = 1 | 2 | 4 | 8
	if e := unix.Prctl(unix.PR_SET_SECUREBITS, securebits, 0, 0, 0); e != nil {
		return e
	}
	h := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3, Pid: 0}
	d := [2]unix.CapUserData{}
	return unix.Capset(&h, &d[0])
}

func filterPDF() error {
	// Validate native syscall ABI before filtering, including the x32 ABI bit.
	arch := uint32(unix.AUDIT_ARCH_X86_64)
	if runtime.GOARCH == "arm64" {
		arch = unix.AUDIT_ARCH_AARCH64
	}
	ld := uint16(unix.BPF_LD | unix.BPF_W | unix.BPF_ABS)
	jeq := uint16(unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K)
	ret := uint16(unix.BPF_RET | unix.BPF_K)
	deny := uint32(unix.SECCOMP_RET_ERRNO) | uint32(unix.EPERM)
	f := []unix.SockFilter{{Code: ld, K: 4}, {Code: jeq, Jt: 1, K: arch}, {Code: ret, K: unix.SECCOMP_RET_KILL_PROCESS}, {Code: ld, K: 0}, {Code: unix.BPF_JMP | unix.BPF_JSET | unix.BPF_K, Jf: 1, K: 0x40000000}, {Code: ret, K: unix.SECCOMP_RET_KILL_PROCESS}}
	// These operations are unnecessary to text extraction. Filesystem isolation
	// and user/network/PID namespaces remain independent of this deny-list.
	blocked := []int{unix.SYS_SOCKET, unix.SYS_SOCKETPAIR, unix.SYS_CONNECT, unix.SYS_BIND, unix.SYS_LISTEN, unix.SYS_ACCEPT, unix.SYS_ACCEPT4, unix.SYS_UNSHARE, unix.SYS_SETNS, unix.SYS_MOUNT, unix.SYS_OPEN_TREE, unix.SYS_MOVE_MOUNT, unix.SYS_FSOPEN, unix.SYS_FSCONFIG, unix.SYS_FSMOUNT, unix.SYS_FSPICK, unix.SYS_MOUNT_SETATTR, unix.SYS_UMOUNT2, unix.SYS_PIVOT_ROOT, unix.SYS_CHROOT, unix.SYS_OPEN_BY_HANDLE_AT, unix.SYS_NAME_TO_HANDLE_AT, unix.SYS_PTRACE, unix.SYS_PROCESS_VM_READV, unix.SYS_PROCESS_VM_WRITEV, unix.SYS_BPF, unix.SYS_KEYCTL, unix.SYS_ADD_KEY, unix.SYS_REQUEST_KEY, unix.SYS_IO_URING_SETUP, unix.SYS_IO_URING_ENTER, unix.SYS_IO_URING_REGISTER, unix.SYS_CLONE, unix.SYS_CLONE3, unix.SYS_EXECVEAT, unix.SYS_REBOOT, unix.SYS_KEXEC_LOAD, unix.SYS_INIT_MODULE, unix.SYS_FINIT_MODULE, unix.SYS_DELETE_MODULE}
	// Native amd64 also exposes legacy fork/vfork. arm64 does not.
	if runtime.GOARCH == "amd64" {
		blocked = append(blocked, 57, 58)
	}
	for _, n := range blocked {
		f = append(f, unix.SockFilter{Code: jeq, Jf: 1, K: uint32(n)}, unix.SockFilter{Code: ret, K: deny})
	}
	f = append(f, unix.SockFilter{Code: ret, K: unix.SECCOMP_RET_ALLOW})
	p := unix.SockFprog{Len: uint16(len(f)), Filter: &f[0]}
	return unix.Prctl(unix.PR_SET_SECCOMP, unix.SECCOMP_MODE_FILTER, uintptr(unsafe.Pointer(&p)), 0, 0)
}

// RunPDFWorker is invoked only by the self-exec child. Refuse direct host
// invocation, root-mapped UID, unexpected PID, or any failed setup step.
func RunPDFWorker(root string, probe bool, page int) error {
	if page < 0 || page > maxPDFPage || probe && page != 0 {
		return ErrPDFIsolation
	}
	runtime.LockOSThread()
	if os.Geteuid() != 0 || os.Getpid() != 1 {
		return ErrPDFIsolation
	}
	mapping, e := os.ReadFile("/proc/self/uid_map")
	if e != nil {
		return e
	}
	fields := strings.Fields(string(mapping))
	if len(fields) != 3 || fields[0] != "0" || fields[2] != "1" {
		return ErrPDFIsolation
	}
	uid, e := strconv.ParseUint(fields[1], 10, 32)
	if e != nil || uid == 0 {
		return ErrPDFIsolation
	}
	if !filepath.IsAbs(root) || filepath.Clean(root) != root || !strings.HasPrefix(filepath.Base(root), "pdf-root-") {
		return ErrPDFIsolation
	}
	st, e := os.Lstat(root)
	if e != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
		return ErrPDFIsolation
	}
	if e = unix.Mount("", "/", "", unix.MS_REC|unix.MS_PRIVATE, ""); e != nil {
		return e
	}
	if e = unix.Mount("tmpfs", root, "tmpfs", unix.MS_NOSUID|unix.MS_NODEV, "size=24m,mode=0700"); e != nil {
		return e
	}
	for _, d := range []string{"/usr/lib", "/lib", "/lib64", "/usr/lib64", "/usr/share/fonts", "/usr/share/poppler", "/etc/fonts"} {
		if st, e = os.Stat(d); e == nil && st.IsDir() {
			if e = bindPDF(root, d, true); e != nil {
				return e
			}
		} else if e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	program := "/usr/bin/pdftotext"
	if page > 0 {
		program = "/usr/bin/pdftoppm"
	}
	if e = bindPDF(root, program, false); e != nil {
		return e
	}
	if e = os.Mkdir(filepath.Join(root, "tmp"), 0700); e != nil {
		return e
	}
	if e = unix.Chroot(root); e != nil {
		return e
	}
	if e = unix.Chdir("/"); e != nil {
		return e
	}
	if e = dropPDFCaps(); e != nil {
		return e
	}
	// The PDF has no access to the application, configuration, other documents,
	// host devices, /proc, /sys, sockets or the host network. CPU and AS limits
	// apply after the Go setup and survive exec. No shell is involved.
	for _, lim := range []struct {
		res int
		v   uint64
	}{{unix.RLIMIT_CORE, 0}, {unix.RLIMIT_AS, 384 << 20}, {unix.RLIMIT_CPU, 8}, {unix.RLIMIT_FSIZE, 256 << 10}, {unix.RLIMIT_NOFILE, 64}} {
		if e = unix.Setrlimit(lim.res, &unix.Rlimit{Cur: lim.v, Max: lim.v}); e != nil {
			return e
		}
	}
	if e = filterPDF(); e != nil {
		return e
	}
	if probe {
		for _, p := range []string{"/proc/self/status", "/home", "/etc/passwd", "/run", "/sys"} {
			if _, e = os.Stat(p); !os.IsNotExist(e) {
				return ErrPDFIsolation
			}
		}
		fd, e := unix.Socket(unix.AF_INET, unix.SOCK_STREAM, 0)
		if e == nil {
			unix.Close(fd)
			return ErrPDFIsolation
		}
		if !errors.Is(e, unix.EPERM) {
			return ErrPDFIsolation
		}
		if e = unix.Mount("tmpfs", "/tmp", "tmpfs", 0, ""); !errors.Is(e, unix.EPERM) {
			return ErrPDFIsolation
		}
		fmt.Print("PDF-SANDBOX-OK")
		os.Exit(0)
	}
	env := []string{"LANG=C.UTF-8", "PATH=/usr/bin", "HOME=/tmp", "XDG_CACHE_HOME=/tmp"}
	if page > 0 {
		p := strconv.Itoa(page)
		return unix.Exec(program, []string{"pdftoppm", "-f", p, "-l", p, "-singlefile", "-scale-to", strconv.Itoa(pdfPixels), "-hide-annotations", "-png", "-"}, env)
	}
	return unix.Exec(program, []string{"pdftotext", "-enc", "UTF-8", "-nopgbrk", "-", "-"}, env)
}

// RenderPDFPage returns only a bounded PNG, never active PDF content. The
// untrusted parser runs with the same fail-closed namespaces as text extraction.
// Decode dimensions before allocating an image, then re-encode without metadata.
func RenderPDFPage(ctx context.Context, filename, staging string, page int) ([]byte, error) {
	if page < 1 || page > maxPDFPage {
		return nil, ErrFormat
	}
	f, e := os.Open(filename)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 32<<20 || st.Size() < 5 {
		return nil, ErrFormat
	}
	raw, limited, e := runPDFWorker(ctx, f, staging, false, page)
	if e != nil {
		return nil, e
	}
	if limited {
		return nil, ErrFormat
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(raw))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > pdfPixels || cfg.Height > pdfPixels {
		return nil, ErrFormat
	}
	img, e := png.Decode(bytes.NewReader(raw))
	if e != nil {
		return nil, ErrFormat
	}
	var clean bytes.Buffer
	if e = png.Encode(&clean, img); e != nil || clean.Len() > maxPDFImage {
		return nil, ErrFormat
	}
	return clean.Bytes(), nil
}
