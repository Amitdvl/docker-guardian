//go:build darwin

package monitor

/*
#include <mach/mach.h>
#include <mach/mach_host.h>
#include <mach/vm_statistics.h>
#include <sys/sysctl.h>

static uint64_t dg_total_mem_bytes(void) {
	int mib[2] = {CTL_HW, HW_MEMSIZE};
	uint64_t size = 0;
	size_t size_len = sizeof(size);
	if (sysctl(mib, 2, &size, &size_len, NULL, 0) != 0) {
		return 0;
	}
	return size;
}

static kern_return_t dg_vm_stats(vm_statistics64_data_t *stats, uint64_t *page_size) {
	vm_size_t vm_page_size = 0;
	if (host_page_size(mach_host_self(), &vm_page_size) != KERN_SUCCESS) {
		return KERN_FAILURE;
	}
	mach_msg_type_number_t count = HOST_VM_INFO64_COUNT;
	kern_return_t result = host_statistics64(mach_host_self(), HOST_VM_INFO64, (host_info64_t)stats, &count);
	*page_size = (uint64_t)vm_page_size;
	return result;
}
*/
import "C"

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func ReadMemoryUsagePercent() (float64, error) {
	total := uint64(C.dg_total_mem_bytes())
	if total == 0 {
		return 0, fmt.Errorf("hw.memsize returned zero")
	}

	var stats C.vm_statistics64_data_t
	var pageSize C.uint64_t
	if result := C.dg_vm_stats(&stats, &pageSize); result != C.KERN_SUCCESS {
		return 0, fmt.Errorf("host_statistics64 failed: %d", result)
	}

	// Approximate "memory used" similarly to Activity Monitor's pressure-centric view.
	usedPages := uint64(stats.active_count) + uint64(stats.wire_count) + uint64(stats.compressor_page_count)
	usedBytes := usedPages * uint64(pageSize)
	return float64(usedBytes) * 100 / float64(total), nil
}

func ReadRootDiskUsagePercent() (float64, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs("/", &stat); err != nil {
		return 0, fmt.Errorf("statfs(/): %w", err)
	}
	if stat.Blocks == 0 {
		return 0, fmt.Errorf("statfs(/) returned zero blocks")
	}

	used := stat.Blocks - stat.Bavail
	return float64(used) * 100 / float64(stat.Blocks), nil
}
