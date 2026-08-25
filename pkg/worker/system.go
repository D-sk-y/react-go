package worker

import (
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

type SystemUsage struct {
	cpuUsage    float64 `json:"cpuUsage"`
	memoryUsage float64 `json:"memoryUsage"`
	diskUsage   float64 `json:"diskUsage"`
}

func NewSystemUsage() *SystemUsage {
	return &SystemUsage{}
}

func (s *SystemUsage) TickSystemUsage() {
	// 1. 内存（瞬时快照，字节单位）
	v, _ := mem.VirtualMemory()

	// 2. CPU 使用率（注意：是采样值，需要传间隔）
	percent, _ := cpu.Percent(time.Second, false)

	// 3. 磁盘（按分区/盘符逐个统计）
	u, _ := disk.Usage("/")

	// 磁盘占比转百分数（0-100），与 cpu/memory 字段保持一致
	s.diskUsage = float64(u.Used) / float64(u.Total) * 100
	s.cpuUsage = percent[0]
	s.memoryUsage = v.UsedPercent
}

// GetCPUUsage 返回最近一次采样的 CPU 使用率（百分比 0-100）
// 供 handler 读取，字段保持私有通过方法导出
func (s *SystemUsage) GetCPUUsage() float64 {
	return s.cpuUsage
}

// GetMemoryUsage 返回最近一次采样的内存使用率（百分比 0-100）
func (s *SystemUsage) GetMemoryUsage() float64 {
	return s.memoryUsage
}

// GetDiskUsage 返回最近一次采样的磁盘使用率（百分比 0-100）
func (s *SystemUsage) GetDiskUsage() float64 {
	return s.diskUsage
}
