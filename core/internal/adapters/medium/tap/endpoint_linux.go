package tap

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"runtime"
	"sync"

	"github.com/shanth1/polygon/core/internal/domain"
	"github.com/vishvananda/netlink"
	"github.com/vishvananda/netns"
	"golang.org/x/sys/unix"
)

const tapPollTimeoutMs = 100

type tapEndpoint struct {
	fd        int
	done      chan struct{}
	mu        sync.Mutex
	wg        sync.WaitGroup
	closed    bool
	closeOnce sync.Once
	closeErr  error
}

func newTapEndpoint(fd int) *tapEndpoint {
	return &tapEndpoint{fd: fd, done: make(chan struct{})}
}

func (e *tapEndpoint) Read(buffer []byte) (int, error) {
	if !e.begin() {
		return 0, os.ErrClosed
	}
	defer e.wg.Done()
	for {
		if err := e.wait(unix.POLLIN); err != nil {
			return 0, err
		}
		read, err := unix.Read(e.fd, buffer)
		if err == unix.EINTR || err == unix.EAGAIN {
			continue
		}
		return read, err
	}
}

func (e *tapEndpoint) Write(buffer []byte) (int, error) {
	if !e.begin() {
		return 0, os.ErrClosed
	}
	defer e.wg.Done()
	for {
		if err := e.wait(unix.POLLOUT); err != nil {
			return 0, err
		}
		written, err := unix.Write(e.fd, buffer)
		if err == unix.EINTR || err == unix.EAGAIN {
			continue
		}
		return written, err
	}
}

func (e *tapEndpoint) Close() error {
	e.closeOnce.Do(func() {
		e.mu.Lock()
		e.closed = true
		close(e.done)
		e.mu.Unlock()
		e.wg.Wait()
		e.closeErr = unix.Close(e.fd)
	})
	return e.closeErr
}

func (e *tapEndpoint) begin() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return false
	}
	e.wg.Add(1)
	return true
}

func (e *tapEndpoint) wait(events int16) error {
	for {
		select {
		case <-e.done:
			return os.ErrClosed
		default:
		}
		descriptors := []unix.PollFd{{Fd: int32(e.fd), Events: events}}
		_, err := unix.Poll(descriptors, tapPollTimeoutMs)
		if err == unix.EINTR {
			continue
		}
		return err
	}
}

func openEndpoint(namespace string, node domain.Node, prefix netip.Prefix) (opened endpoint, err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hostNamespace, err := netns.Get()
	if err != nil {
		return nil, fmt.Errorf("open host network namespace: %w", err)
	}
	defer hostNamespace.Close()
	containerNamespace, err := netns.GetFromPath(namespace)
	if err != nil {
		return nil, fmt.Errorf("open container network namespace: %w", err)
	}
	defer containerNamespace.Close()
	if err := netns.Set(containerNamespace); err != nil {
		return nil, fmt.Errorf("enter container network namespace: %w", err)
	}
	defer func() {
		if restoreErr := netns.Set(hostNamespace); restoreErr != nil {
			if opened != nil {
				_ = opened.Close()
				opened = nil
			}
			err = errors.Join(err, fmt.Errorf("restore host network namespace: %w", restoreErr))
		}
	}()

	descriptor, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("open /dev/net/tun: %w", err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = unix.Close(descriptor)
		}
	}()
	request, err := unix.NewIfreq("eth0")
	if err != nil {
		return nil, fmt.Errorf("create TAP request: %w", err)
	}
	request.SetUint16(unix.IFF_TAP | unix.IFF_NO_PI)
	if err := unix.IoctlIfreq(descriptor, unix.TUNSETIFF, request); err != nil {
		return nil, fmt.Errorf("create TAP eth0: %w", err)
	}
	link, err := netlink.LinkByName("eth0")
	if err != nil {
		return nil, fmt.Errorf("find TAP eth0: %w", err)
	}
	hardwareAddress, err := net.ParseMAC(node.MAC)
	if err != nil {
		return nil, fmt.Errorf("parse node MAC: %w", err)
	}
	if err := netlink.LinkSetHardwareAddr(link, hardwareAddress); err != nil {
		return nil, fmt.Errorf("set TAP MAC: %w", err)
	}
	address, err := netlink.ParseAddr(fmt.Sprintf("%s/%d", node.IP, prefix.Bits()))
	if err != nil {
		return nil, fmt.Errorf("parse node address: %w", err)
	}
	if err := netlink.AddrAdd(link, address); err != nil {
		return nil, fmt.Errorf("assign TAP address: %w", err)
	}
	if err := netlink.LinkSetUp(link); err != nil {
		return nil, fmt.Errorf("bring TAP up: %w", err)
	}
	keep = true
	return newTapEndpoint(descriptor), nil
}
